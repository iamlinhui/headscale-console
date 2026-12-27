package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"meshconsole/internal/auth"
	"meshconsole/internal/config"
	"meshconsole/internal/webassets"
	"meshconsole/internal/webserver"
)

func runHealthcheck(configPath string) int {
	port := 3080
	if cfg, err := config.LoadFile(configPath, os.LookupEnv); err == nil && cfg.Port > 0 {
		port = cfg.Port
	} else if envPort := os.Getenv("PORT"); envPort != "" {
		if n, err := strconv.Atoi(envPort); err == nil && n > 0 && n <= 65535 {
			port = n
		}
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/api/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func main() {
	var cfg config.Config
	var err error
	if len(os.Args) == 2 && os.Args[1] == "preview" {
		pw := make([]byte, 12)
		if _, err = rand.Read(pw); err != nil {
			log.Fatal("cannot generate preview credentials")
		}
		password := base64.RawURLEncoding.EncodeToString(pw)
		hash, e := auth.HashPassword(password)
		if e != nil {
			log.Fatal("cannot hash preview password")
		}
		values := map[string]string{"APP_ENV": "development", "HOST": "127.0.0.1", "PORT": "3080", "CONSOLE_ORIGIN": "http://127.0.0.1:3080", "COOKIE_SECURE": "false", "DEMO_MODE": "true", "CONSOLE_USERNAME": "admin", "CONSOLE_PASSWORD_HASH": hash, "HEADSCALE_URL": "http://headscale:9981", "HEADSCALE_PUBLIC_URL": "https://headscale.example.com", "HEADSCALE_API_KEY": "DEMO_INVALID_SERVER_ONLY"}
		cfg, err = config.Load(func(k string) string { return values[k] })
		fmt.Printf("Local Go preview: http://127.0.0.1:3080\nTemporary username: admin\nTemporary password: %s\n", password)
	} else {
		flags := flag.NewFlagSet("mesh-console", flag.ExitOnError)
		configPath := flags.String("config", "config.yaml", "path to console YAML configuration")
		healthcheck := flags.Bool("healthcheck", false, "probe local /api/health and exit 0 when healthy")
		_ = flags.Parse(os.Args[1:])
		if flags.NArg() != 0 {
			log.Fatal("usage: mesh-console [-config config.yaml] [-healthcheck] or mesh-console preview")
		}
		if *healthcheck {
			os.Exit(runHealthcheck(*configPath))
		}
		cfg, err = config.LoadFile(*configPath, os.LookupEnv)
	}
	if err != nil {
		log.Fatalf("startup refused: %v", err)
	}
	frontend, err := fs.Sub(webassets.Frontend, "static/dist")
	if err != nil {
		log.Fatalf("embedded frontend unavailable: %v", err)
	}
	handler, err := webserver.New(cfg, frontend)
	if err != nil {
		log.Fatalf("invalid server or upstream configuration: %v", err)
	}
	server := &http.Server{Addr: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 70 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 16}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	shutdownDone := make(chan struct{})
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		close(shutdownDone)
	}()
	log.Printf("Go console listening on %s", server.Addr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listener failed on %s: %v", server.Addr, err)
	}
	<-shutdownDone
}
