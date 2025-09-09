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

var bdPointer *sql.DB

func main() {

	//var err error
	var opt string
	var err error

	bdPointer, err = prepareBD()
	defer bdPointer.Close()

	scanner := bufio.NewScanner(os.Stdin)

	if err != nil {
		log.Fatal("error: %w", err)
	}

	fmt.Println("0-Cadastrar, 1-Recuperar")

	if scanner.Scan() {

		opt = scanner.Text()
	}
	switch opt {
	case "0":
		saveURL()
	case "1":
		findURL()
	}

}

func prepareBD() (*sql.DB, error) {

	db, err := sql.Open("sqlite3", "./meudb.db")

	if err != nil {
		return nil, fmt.Errorf("falha ao preparar bd %w", err)

	}

	err = db.Ping()
	if err != nil {
		//	log.Fatal("TESTE")
		db.Close()
		return nil, fmt.Errorf("nao conectou ao bd %w", err)
	}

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

	return db, err

}

func saveURL() {
	var url string
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf("URL: ")
	if scanner.Scan() {
		url = scanner.Text()

		insertStmt, err := bdPointer.Prepare("INSERT INTO url (originalURL, shortID) VALUES (?, ?)")
		if err != nil {
			log.Fatal("erro ao preparar inserção", err)
		}

		_, err = insertStmt.Exec(url, CreateShortUUID())

		if err != nil {
			log.Fatal("erro a inserir dados", err)
		}
		log.Println("Dados salvos ao bd")
	}
}

func findURL() {
	var newURL string
	var err error
	scanner := bufio.NewScanner(os.Stdin)
	var uuid string
	fmt.Printf("Código: ")
	if scanner.Scan() {

		uuid = scanner.Text()
		if uuid != "" {
			newURL, err = GetLongURL(bdPointer, uuid)
			if err != nil {
				log.Println(err)
			}
			if newURL != "" {
				fmt.Printf("URL ACHADO: %s\n", newURL)
			}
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
			return "", fmt.Errorf("nenhum url achado pro shortid %s", shortID)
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
