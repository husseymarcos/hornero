package commands

import (
	"context"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

type PushKeys struct {
	show  bool
	force bool
}

func (*PushKeys) Name() string        { return "push:keys" }
func (*PushKeys) Description() string { return "Generar claves VAPID para los avisos push" }

func (p *PushKeys) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&p.show, "show", false, "Imprimir las claves sin cambiar .env")
	flags.BoolVar(&p.force, "force", false, "Reemplazar claves VAPID existentes en .env")
}

func (p *PushKeys) Run(ctx context.Context, c *console.Console) error {
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return err
	}

	if p.show {
		c.Line("VAPID_PUBLIC_KEY=" + publicKey)
		c.Line("VAPID_PRIVATE_KEY=" + privateKey)
		return nil
	}

	basePath := config.From(ctx).App.BasePath
	if basePath == "" {
		basePath = "."
	}
	path := filepath.Join(basePath, ".env")
	contents, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		contents, err = os.ReadFile(filepath.Join(basePath, ".env.example"))
		if errors.Is(err, fs.ErrNotExist) {
			contents = nil
			err = nil
		}
	}
	if err != nil {
		return err
	}

	updated := string(contents)
	if existing := envValue(updated, "VAPID_PRIVATE_KEY"); existing != "" && !p.force {
		return errors.New("ya hay claves VAPID en .env; pasá `--force` para reemplazarlas")
	}
	updated = setEnvValue(updated, "VAPID_PUBLIC_KEY", publicKey)
	updated = setEnvValue(updated, "VAPID_PRIVATE_KEY", privateKey)
	if envValue(updated, "VAPID_SUBJECT") == "" {
		updated = setEnvValue(updated, "VAPID_SUBJECT", "hola@example.com")
	}
	if err := os.WriteFile(path, []byte(updated), 0o600); err != nil {
		return err
	}

	c.Line("VAPID_PUBLIC_KEY=" + publicKey)
	c.Success("Claves VAPID guardadas en .env. La clave privada queda solo en el servidor.")

	return nil
}

func envValue(contents, key string) string {
	pattern := regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?` + regexp.QuoteMeta(key) + `[ \t]*=[ \t]*(.*?)[ \t]*$`)
	match := pattern.FindStringSubmatch(contents)
	if len(match) < 2 {
		return ""
	}
	return strings.Trim(match[1], `"'`)
}

func setEnvValue(contents, key, value string) string {
	pattern := regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?` + regexp.QuoteMeta(key) + `[ \t]*=.*$`)
	line := key + "=" + value
	if pattern.MatchString(contents) {
		return pattern.ReplaceAllLiteralString(contents, line)
	}
	if contents != "" && !strings.HasSuffix(contents, "\n") {
		contents += "\n"
	}
	return contents + line + "\n"
}
