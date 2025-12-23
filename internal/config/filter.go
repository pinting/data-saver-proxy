package config

type Action int

const (
	_ Action = iota
	ActionKeep
	ActionImage
)

type Filter struct {
	Name   string `json:"name"`
	Action Action `json:"action"`
}
