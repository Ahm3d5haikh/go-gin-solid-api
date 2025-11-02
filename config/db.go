package config

import(
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func ConnectDB()  {
	//Load Env File

	if err := godotenv.Load(); err != nil{
		log.Println(" No .env file found — using system environment variables")
	}

	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",user,pass,host,port,name)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("❌ Error opening DB:", err)
	}

	// Check connection
	if err = db.Ping(); err != nil {
		log.Fatal("❌ Could not connect to DB:", err)
	}

	DB = db
	fmt.Println("✅ Database connected successfully!")

	// Create table if not exists
	query := `
	CREATE TABLE IF NOT EXISTS books (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(100),
		author VARCHAR(100)
	);`
	if _, err := db.Exec(query); err != nil {
		log.Fatal("❌ Failed to create table:", err)
	}
	fmt.Println("✅ Table ready!")

}