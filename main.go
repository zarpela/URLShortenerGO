package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/lithammer/shortuuid"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	fmt.Printf("URL: ")
	var url string
	var uuid string
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		url = scanner.Text()
	}

	db, err := sql.Open("sqlite3", "./meudb.db")

	if err != nil {
		log.Println("falha ao preparar bd")
	}
	err = db.Ping()
	if err != nil {
		log.Fatal("Erro ao conectar")
	}

	defer db.Close()

	log.Println("Conexão estabelecida")

	createTable := `
		CREATE TABLE IF NOT EXISTS url (
				originalURL TEXT NOT NULL,
				shortID CHAR(8) NOT NULL UNIQUE
				)
				`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal("error creating table, ", err)
	}

	insertStmt, err := db.Prepare("INSERT INTO url (originalURL, shortID) VALUES (?, ?)")
	if err != nil {
		log.Fatal("erro ao preparar inserção", err)
	}

	_, err = insertStmt.Exec(url, CreateShortUUID())

	if err != nil {
		log.Fatal("erro a inserir dados", err)
	}
	log.Println("Dados salvos ao bd")

	var newURL string
	fmt.Printf("Código: ")
	if scanner.Scan() {
		uuid = scanner.Text()
		if uuid != "" {
			newURL, err = GetLongURL(db, uuid)
			if err != nil {
				log.Println(err)
			}
			fmt.Printf("URL ACHADO: %s\n", newURL)
		} else {
			fmt.Printf("INPUT MALFORMADO\n")
		}

	}

}

func GetLongURL(db *sql.DB, shortID string) (string, error) {
	selectSQL := `SELECT originalURL FROM url WHERE shortID = ?`

	var originalURL string

	err := db.QueryRow(selectSQL, shortID).Scan(&originalURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("nenhum url achado pro shortid %s\n", shortID)
		}
		return "", err
	}
	return originalURL, nil
}

func CreateShortUUID() string {
	var response string = shortuuid.New()
	fmt.Printf("Código do UUID: %s\n", response)
	return response
}
