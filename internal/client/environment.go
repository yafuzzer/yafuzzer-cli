package client

import (
	"context"
	"fmt"
)

type Input struct {
	Language  string            `json:"language"`
	Version   string            `json:"version,omitempty"`
	Engine    string            `json:"engine,omitempty"`
	System    []string          `json:"system,omitempty"`
	Manifests map[string]string `json:"manifests,omitempty"`
}
type EnvironmentProfile struct {
	Language string            `json:"language"`
	Version  string            `json:"version"`
	Tools    map[string]string `json:"tools"`
	Engines  []string          `json:"engines"`
}
type Lock struct {
	Format   int                `json:"format"`
	Input    Input              `json:"input"`
	Profile  EnvironmentProfile `json:"profile"`
	Packages map[string]string  `json:"packages"`
	Builder  string             `json:"builder"`
	Base     string             `json:"base"`
	Image    string             `json:"image"`
	Watchdog string             `json:"watchdog"`
}
type Resources struct {
	CPU    int `json:"cpu"`
	Memory int `json:"memory_mib"`
}
type Snapshot struct {
	Revision   int64     `json:"revision"`
	Generation int64     `json:"generation"`
	Digest     string    `json:"digest"`
	Resources  Resources `json:"resources"`
	Lock       *Lock     `json:"lock,omitempty"`
}
type Change struct {
	Input      Input     `json:"input"`
	Digest     string    `json:"digest"`
	Generation int64     `json:"generation"`
	Partial    bool      `json:"partial"`
	Resources  Resources `json:"resources"`
}
type Resolution struct {
	Lock   Lock   `json:"lock"`
	Digest string `json:"digest"`
	Cached bool   `json:"cached"`
}

func (p Profile) RequireEnvironment() error {
	if p.Environments != "v1" {
		return fmt.Errorf("server does not support project environments, upgrade yafd")
	}
	return nil
}
func (c *Client) Environment(ctx context.Context, id string) (Snapshot, error) {
	var current Snapshot
	if id == "" {
		return current, nil
	}
	err := c.Read(ctx, Path("projects", id, "environment"), &current)
	return current, err
}
