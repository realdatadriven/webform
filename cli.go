package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"webform/internal/database"
)

func parseImportArgs(args []string) (string, bool, error) {
	if len(args) == 0 || (args[0] != "--import" && !strings.HasPrefix(args[0], "--import=")) {
		return "", false, nil
	}

	flags := flag.NewFlagSet("webform", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	importPath := flags.String("import", "", "execute SQL from FILE against the WebForm database")
	if err := flags.Parse(args); err != nil {
		return "", true, err
	}
	if *importPath == "" {
		return "", true, fmt.Errorf("--import requires a SQL file path")
	}
	if flags.NArg() != 0 {
		return "", true, fmt.Errorf("--import accepts one SQL file path")
	}
	return *importPath, true, nil
}

func runSQLImport(path string) error {
	script, err := readSQLImport(path)
	if err != nil {
		return err
	}
	db, err := database.Open("")
	if err != nil {
		return fmt.Errorf("open WebForm database: %w", err)
	}
	importErr := executeSQLImport(db, path, script)
	closeErr := db.Close()
	if importErr != nil {
		return importErr
	}
	if closeErr != nil {
		return fmt.Errorf("close WebForm database: %w", closeErr)
	}
	return nil
}

func importSQLFile(db *database.DB, path string) error {
	script, err := readSQLImport(path)
	if err != nil {
		return err
	}
	return executeSQLImport(db, path, script)
}

func readSQLImport(path string) ([]byte, error) {
	script, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read SQL import %q: %w", path, err)
	}
	if strings.TrimSpace(string(script)) == "" {
		return nil, fmt.Errorf("SQL import %q is empty", path)
	}
	return script, nil
}

func executeSQLImport(db *database.DB, path string, script []byte) error {
	if _, err := db.SQL.ExecContext(context.Background(), string(script)); err != nil {
		return fmt.Errorf("execute SQL import %q: %w", path, err)
	}
	return nil
}
