package main

import (
	"fmt"
	"golang_supabase/database"
	"golang_supabase/handlers"
	"golang_supabase/models"
	"golang_supabase/repositories"
	services "golang_supabase/service"
	"log"
	"net/http"
	"strings"

	"github.com/spf13/viper"
)

func main() {
	viper.SetConfigFile(".env")
	_ = viper.ReadInConfig()
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	config := models.Config{
		Port:   viper.GetString("PORT"),
		DBConn: viper.GetString("DBCONN"),
	}

	log.Println("DBCONN =", config.DBConn)

	db, err := database.InitDB(config.DBConn)
	if err != nil {
		log.Fatal("failed to init database:", err)
	}
	defer db.Close()

	addr := "0.0.0.0:" + config.Port

	fmt.Println("server jalan di port", addr)

	productRepo := repositories.NewProductRepository(db)
	productService := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productService)

	http.HandleFunc("/api/produk", productHandler.HandleProducts)
	http.HandleFunc("/api/produk/", productHandler.HandleProductByID)

	log.Fatal(http.ListenAndServe(addr, nil))
}
