package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func safeBaseName(name string) (string, bool) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", false
	}
	clean := filepath.Base(name)
	if clean == "." || clean == ".." || clean != name {
		return "", false
	}
	return clean, true
}

// HTTP
func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("server", "CluckCDN 1.0")
		c.Writer.Header().Set("Content-Type", "text/html;charset=utf-8")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(cors())
	router.Use(gin.Recovery())
	sessionSecret := os.Getenv("CDN_SESSION_SECRET")
	if sessionSecret == "" {
		fmt.Println("WARNING: CDN_SESSION_SECRET not set, falling back to default development secret")
		sessionSecret = "clucknetwork"
	}
	store := cookie.NewStore([]byte(sessionSecret))
	router.Use(sessions.Sessions("cluck_token", store))

	// Index
	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/page/index")
	})
	// 404
	router.NoRoute(func(context *gin.Context) {
		context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
		context.String(404, `{"status":"404"}`)
	})
	// Status
	router.GET("/status", func(context *gin.Context) {
		context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
		context.String(200, `{"status":"ok"}`)
	})
	// Static
	router.GET("/static/:filename", func(context *gin.Context) {
		filename, ok := safeBaseName(context.Param("filename"))
		if !ok {
			context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			context.String(403, `{"status":"403"}`)
			return
		}
		filetext, err := os.ReadFile(filepath.Join("static", filename))
		if err != nil {
			context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			context.String(404, `{"status":"404"}`)
			return
		}
		context.Writer.Header().Set("Content-Type", "text/plain;charset=utf-8")
		context.String(200, string(filetext))
	})
	// Script (CSS/JS)
	router.GET("/script/:filename", func(context *gin.Context) {
		filename, ok := safeBaseName(context.Param("filename"))
		if !ok {
			context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			context.String(403, `{"status":"403"}`)
			return
		}
		fileExt := filepath.Ext(filename)
		if fileExt != ".js" && fileExt != ".css" {
			context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			context.String(403, `{"status":"403"}`)
			return
		}
		filetext, err := os.ReadFile(filepath.Join("script", filename))
		if err != nil {
			context.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			context.String(404, `{"status":"404"}`)
			return
		}
		if fileExt == ".js" {
			context.Writer.Header().Set("Content-Type", "text/javascript;charset=utf-8")
		} else {
			context.Writer.Header().Set("Content-Type", "text/css;charset=utf-8")
		}
		context.String(200, string(filetext))
	})
	// Html
	router.GET("/page/:name", func(c *gin.Context) {
		session := sessions.Default(c)
		name, ok := safeBaseName(c.Param("name"))
		if !ok {
			c.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
			c.String(403, `{"status":"403"}`)
			return
		}
		if session.Get("login") == "ok" || name == "login" {
			file, err := os.ReadFile(filepath.Join("html", name+".html"))
			if err != nil {
				c.Writer.Header().Set("Content-Type", "application/json;charset=utf-8")
				c.String(404, `{"status":"404"}`)
				return
			}
			c.String(200, string(file))
		} else {
			c.Redirect(302, "/page/login")
		}
	})

	router.GET("/install.sh", getInstall) // Install Shell
	router.GET("/config.yaml", getConfig) // Get Config
	router.GET("/vhost.conf", getVhost)   // Get Vhost Config
	router.GET("tls.zip", getTls)         // Get TLS

	// API
	router.POST("/api/login", loginApi)                    // Login
	router.POST("/api/postNodeApi", postNodeApi)           // POST 節點 API
	router.POST("/api/nodeList", nodeList)                 // 節點列表
	router.POST("/api/updateNodeStatus", updateNodeStatus) // 節點狀態
	router.POST("/api/setAllStatus", setAllStatus)         // 設定所有節點狀態
	router.POST("/api/getHttpToken", getHttpToken)         // Get Token

	router.POST("/api/websiteList", websiteList) // 網站列表

	router.POST("/api/delNode", delNode)       // 刪節點
	router.POST("/api/addNode", addNode)       // 加節點
	router.POST("/api/addWebSite", addWebSite) // 加網站
	router.POST("/api/delWebSite", delWebSite) // 刪網站

	// Run with graceful shutdown
	listenAddr := os.Getenv("CDN_LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = ":80"
	}
	srv := &http.Server{
		Addr:    listenAddr,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Printf("CluckCDN Ctrl Starting on %s ...\n", listenAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			stop()
		}
	}()

	<-ctx.Done()
	fmt.Println("Shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "Shutdown error: %v\n", err)
	}
}
