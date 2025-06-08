package goproxy

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"io"
	"net/http"
	"time"
)

// Docs https://go.dev/ref/mod#goproxy-protocol

const (
	urlList   = "https://proxy.golang.org/%s/@v/list"
	urlMod    = "https://proxy.golang.org/%s/@v/%s.mod"
	urlInfo   = "https://proxy.golang.org/%s/@v/%s.info"
	urlLatest = "https://proxy.golang.org/%s/@latest"
)

type GoProxy struct {
	client *http.Client
	log    *zap.Logger
}

func New(client *http.Client, log *zap.Logger) *GoProxy {
	if client == nil {
		client = http.DefaultClient
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &GoProxy{client, log.Named("goproxy")}
}

func (g *GoProxy) request(ctx context.Context, url string, log *zap.Logger) (r io.ReadCloser, err error) {
	log = log.With(zap.String("url", url))
	start := time.Now()
	defer func() { log.Debug("request", zap.Duration("duration", time.Since(start))) }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		log.Error("http.NewRequestWithContext", zap.Error(err))
		return
	}

	resp, err := g.client.Do(req)
	if err != nil {
		log.Error("client.Do", zap.Error(err))
		return
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// List - returns a list of known versions of the given module
func (g *GoProxy) List(ctx context.Context, pkg string) (t []string, err error) {
	log := g.log.Named("tags").With(zap.String("pkg", pkg))
	reader, err := g.request(ctx, fmt.Sprintf(urlList, pkg), log)
	if err != nil {
		return
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		t = append(t, scanner.Text())
	}
	if err = scanner.Err(); err != nil {
		log.Error("scanner.Err", zap.Error(err))
		return
	}

	return
}

// Mod - returns the go.mod file for a specific version of a module
func (g *GoProxy) Mod(ctx context.Context, pkg, ver string) (b []byte, err error) {
	log := g.log.Named("mod").With(zap.String("pkg", pkg), zap.String("ver", ver))
	reader, err := g.request(ctx, fmt.Sprintf(urlMod, pkg, ver), log)
	if err != nil {
		return
	}
	defer reader.Close()

	b, err = io.ReadAll(reader)
	if err != nil {
		log.Error("io.ReadAll", zap.Error(err))
		return
	}

	return
}

// Info - Returns JSON-formatted metadata for a specific version of a module
func (g *GoProxy) Info(ctx context.Context, pkg, ver string) (v *VersionInfo, err error) {
	log := g.log.Named("mod").With(zap.String("pkg", pkg), zap.String("ver", ver))
	reader, err := g.request(ctx, fmt.Sprintf(urlInfo, pkg, ver), log)
	if err != nil {
		return
	}
	defer reader.Close()

	b, err := io.ReadAll(reader)
	if err != nil {
		log.Error("io.ReadAll", zap.Error(err))
		return
	}
	log = log.With(zap.ByteString("body", b))

	vi := VersionInfo{}
	err = json.Unmarshal(b, &vi)
	if err != nil {
		log.Error("json.Unmarshal", zap.Error(err))
		return
	}

	return &vi, nil
}

// Latest - returns JSON-formatted metadata about the latest known version of a module
func (g *GoProxy) Latest(ctx context.Context, pkg string) (v *VersionInfo, err error) {
	log := g.log.Named("mod").With(zap.String("pkg", pkg))
	reader, err := g.request(ctx, fmt.Sprintf(urlLatest, pkg), log)
	if err != nil {
		return
	}
	defer reader.Close()

	b, err := io.ReadAll(reader)
	if err != nil {
		log.Error("io.ReadAll", zap.Error(err))
		return
	}
	log = log.With(zap.ByteString("body", b))

	vi := VersionInfo{}
	err = json.Unmarshal(b, &vi)
	if err != nil {
		log.Error("json.Unmarshal", zap.Error(err))
		return
	}

	return &vi, nil
}
