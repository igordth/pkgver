package github

import (
	"context"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"io"
	"net/http"
)

const urlRepository = "https://api.github.com/repos/%s"
const urlTags = "https://api.github.com/repos/%s"
const urlBranchFileRaw = "https://raw.githubusercontent.com/%s/refs/heads/%s/%s"
const urlTagFileRaw = "https://raw.githubusercontent.com/%s/refs/tags/%s/%s"

type GitHub struct {
	client *http.Client
	log    *zap.Logger
}

func New(log *zap.Logger) *GitHub {
	client := &http.Client{
		Transport: http.DefaultTransport,
		Timeout:   5,
	}
	return &GitHub{client, log.Named("github")}
}

// Raw - read content
func (g *GitHub) Raw(ctx context.Context, url string) (f []byte, err error) {
	log := g.log.Named("read-raw").With(zap.String("url", url))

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
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	f, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Error("io.ReadAll", zap.Error(err))
		return
	}

	return
}

// Read
func (g *GitHub) Read(ctx context.Context, rep, file, branch string, version *string) (f []byte, err error) {
	return
}
