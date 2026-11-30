package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/kpiregistry"
)

func runKPI(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: server kpi import <dir> [--dry-run] | activate <id>@<version> | rollback <id> | list")
	}
	command := args[0]
	dryRun := false
	var sources [][]byte
	var id string
	var version int
	switch command {
	case "import":
		// Accept the documented trailing flag as well as conventional leading flags.
		paths := []string{}
		for _, arg := range args[1:] {
			if arg == "--dry-run" {
				dryRun = true
			} else {
				paths = append(paths, arg)
			}
		}
		if len(paths) != 1 {
			return errors.New("usage: server kpi import <dir> [--dry-run]")
		}
		var err error
		sources, err = readDefinitions(paths[0])
		if err != nil {
			return err
		}
	case "activate":
		if len(args) != 2 {
			return errors.New("usage: server kpi activate <id>@<version>")
		}
		parts := strings.Split(args[1], "@")
		if len(parts) != 2 {
			return errors.New("expected ID@version")
		}
		id = parts[0]
		var err error
		version, err = strconv.Atoi(parts[1])
		if err != nil || version < 1 {
			return errors.New("expected a positive integer version")
		}
	case "rollback":
		if len(args) != 2 {
			return errors.New("usage: server kpi rollback <id>")
		}
		id = args[1]
	case "list":
		if len(args) != 1 {
			return errors.New("usage: server kpi list")
		}
	default:
		return fmt.Errorf("unknown kpi command %q", command)
	}
	if id != "" && !regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,39}$`).MatchString(id) {
		return errors.New("invalid KPI ID")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL required for kpi administration")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	database, err := db.Open(ctx, dsn)
	if err != nil {
		return errors.New("KPI database startup failed; check connectivity and migration permissions")
	}
	defer func() { _ = database.Close() }()
	registry := kpiregistry.New(database)
	var result any
	switch command {
	case "import":
		result, err = registry.Import(ctx, sources, dryRun)
	case "activate":
		result, err = registry.Activate(ctx, id, version)
	case "rollback":
		result, err = registry.Rollback(ctx, id)
	case "list":
		result, err = registry.List(ctx)
	}
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
func readDefinitions(dir string) ([][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.New("cannot read definition directory")
	}
	sources := [][]byte{}
	total := 0
	for _, entry := range entries { // os.ReadDir guarantees filename order.
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 || !entry.Type().IsRegular() {
			return nil, errors.New("definition files must be regular files, no symlinks")
		}
		f, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, errors.New("cannot open definition file")
		}
		info, statErr := f.Stat()
		if statErr != nil || !info.Mode().IsRegular() {
			_ = f.Close()
			return nil, errors.New("definition must be a regular file")
		}
		b, readErr := io.ReadAll(io.LimitReader(f, kpi.MaxDefinitionBytes+1))
		closeErr := f.Close()
		if readErr != nil || closeErr != nil {
			return nil, errors.New("cannot read definition file")
		}
		total += len(b)
		if len(b) > kpi.MaxDefinitionBytes || total > kpi.MaxImportBytes || len(sources) >= kpi.MaxDefinitions {
			return nil, errors.New("resource_limit: definition directory exceeds import limits")
		}
		sources = append(sources, b)
	}
	if len(sources) == 0 {
		return nil, errors.New("definition directory contains no YAML files")
	}
	return sources, nil
}
