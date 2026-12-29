package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/router"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("carregar config: %v", err)
	}

	log.Printf("conectando ao SQL Server em %s (autenticação SQL, usuário %s)", cfg.Database.Host, cfg.Database.User)

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("conectar banco: %v", err)
	}
	defer db.Close()
	log.Println("tabela BUSATO_STAGING_PIREQPAR verificada no SQL Server")

	controlDB, err := database.ConnectControl(cfg.ControlDB.Path)
	if err != nil {
		log.Fatalf("conectar banco de controle: %v", err)
	}
	defer controlDB.Close()
	log.Printf("banco de controle SQLite em %s", cfg.ControlDB.Path)

	keyPath := filepath.Join(filepath.Dir(cfg.ControlDB.Path), secrets.KeyFileName)
	encryptionKey, err := secrets.LoadKey(cfg.EncryptionKey, keyPath)
	if err != nil {
		log.Fatalf("carregar chave de criptografia: %v", err)
	}
	cipher, err := secrets.NewCipher(encryptionKey)
	if err != nil {
		log.Fatalf("preparar criptografia: %v", err)
	}
	if cfg.EncryptionKey == "" {
		log.Printf("chave de criptografia das fontes de dados em %s", keyPath)
	}

	datasourceRepo := datasource.NewRepository(controlDB, cipher)
	if err := datasourceRepo.EncryptStoredProtectedValues(context.Background()); err != nil {
		log.Fatalf("cifrar valores protegidos existentes: %v", err)
	}

	userPool := database.NewUserPool()
	defer userPool.CloseAll()

	r := router.Setup(cfg, db, controlDB, userPool, datasourceRepo, cipher)

	addr := ":" + cfg.Port
	log.Printf("servidor iniciado em http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
