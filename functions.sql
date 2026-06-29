package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/SIGsuite/sigsuite-go-sdk/casbinutil"
	sdkmessaging "github.com/SIGsuite/sigsuite-go-sdk/messaging"
	"github.com/SIGsuite/sigsuite-go-sdk/jwtutil"
	"github.com/SIGsuite/TEMPLATE-BACKEND/config"
	connectsrv "github.com/SIGsuite/TEMPLATE-BACKEND/connect"
	"github.com/SIGsuite/TEMPLATE-BACKEND/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

// @title			TEMPLATE Service
// @version			1.0
// @description		Microservicio template
// @host			localhost:8080
// @BasePath 		/api
//
// @securityDefinitions.apikey	BearerTEMPLATE
// @in							header
// @name						Authorization
// @description				Token JWT con el formato: Bearer {token}
func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error cargando el archivo .env")
	}

	port := os.Getenv("PORT")
	secret := os.Getenv("SECRET_JWT")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	dbSchema := os.Getenv("DB_SCHEMA")

	pool := config.Conectar(dbUser, dbPass, dbConnStr, dbSchema)
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("No se pudo conectar a la base de datos: %v", err)
	}
	fmt.Println("Conexión exitosa a PostgreSQL")

	jwt := jwtutil.NewJWTUtil(secret, "template-service")

	enforcer, err := casbinutil.NewEnforcer()
	if err != nil {
		log.Fatalf("No se pudo inicializar Casbin: %v", err)
	}

	// Consumer de Redpanda para sincronizar reglas Casbin desde auth-backend
	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		sdkmessaging.StartCasbinConsumer(consumerCtx, strings.Split(brokers, ","), enforcer, "template-service-casbin")
	}

	// Mux principal: Connect + REST (Gin) en el mismo puerto
	mux := http.NewServeMux()
	connectsrv.RegisterHandlers(mux, pool)

	r := gin.Default()
	routes.InitRoutes(r, pool, jwt, enforcer)
	mux.Handle("/", r)

	httpSrv := buildServer(port, mux)

	go func() {
		certFile := os.Getenv("TLS_CERT_FILE")
		keyFile := os.Getenv("TLS_KEY_FILE")
		if certFile != "" && keyFile != "" {
			fmt.Printf("Servidor TLS escuchando en :%s\n", port)
			if err := httpSrv.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTPS: error al servir: %v", err)
			}
		} else {
			fmt.Printf("Servidor h2c escuchando en :%s\n", port)
			if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTP: error al servir: %v", err)
			}
		}
	}()
	fmt.Printf("Servidor escuchando en :%s\n", port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Apagando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Printf("HTTP shutdown forzado: %v", err)
	}

	log.Println("Servidor detenido.")
}

// buildServer construye el *http.Server con mTLS si existe CA_CERT_FILE,
// con TLS simple si hay TLS_CERT_FILE/TLS_KEY_FILE, o con h2c si no hay certs.
func buildServer(port string, handler http.Handler) *http.Server {
	caFile := os.Getenv("CA_CERT_FILE")

	if caFile == "" {
		return &http.Server{
			Addr:    ":" + port,
			Handler: h2c.NewHandler(handler, &http2.Server{}),
		}
	}

	caCert, err := os.ReadFile(caFile)
	if err != nil {
		log.Fatalf("No se pudo leer CA cert: %v", err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCert) {
		log.Fatalf("CA cert inválido")
	}

	return &http.Server{
		Addr:    ":" + port,
		Handler: handler,
		TLSConfig: &tls.Config{
			ClientAuth: tls.RequireAndVerifyClientCert,
			ClientCAs:  caPool,
			NextProtos: []string{"h2"},
		},
	}
}
