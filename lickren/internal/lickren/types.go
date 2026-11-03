package lickren

import "time"

const (
	StateVersion = 1
	DefaultImage = "docker.io/library/alpine:3.22"
)

type Rule struct {
	Protocol string `json:"protocol"`
	CIDR     string `json:"cidr"`
	Port     uint16 `json:"port,omitempty"`
}

type Policy struct {
	Revision int    `json:"revision"`
	Allow    []Rule `json:"allow,omitempty"`
	Deny     []Rule `json:"deny,omitempty"`
}

type Port struct {
	Host  uint16 `json:"host"`
	Guest uint16 `json:"guest"`
	Proto string `json:"proto"`
}

type Mount struct {
	Host string `json:"host"`
	RO   bool   `json:"ro"`
}

type Sandbox struct {
	Name          string    `json:"name"`
	Agent         string    `json:"agent,omitempty"`
	Image         string    `json:"image"`
	ContainerID   string    `json:"containerId"`
	Status        string    `json:"status"`
	Created       time.Time `json:"created"`
	Workspace     string    `json:"workspace,omitempty"`
	ExtraMounts   []Mount   `json:"extraMounts,omitempty"`
	CPU           uint8     `json:"cpu"`
	MemoryMiB     uint32    `json:"memoryMiB"`
	Env           []string  `json:"env,omitempty"`
	Policy        Policy    `json:"policy"`
	Ports         []Port    `json:"ports,omitempty"`
	GatewayPID    int       `json:"gatewayPid,omitempty"`
	GatewaySocket string    `json:"gatewaySocket,omitempty"`
	MAC           string    `json:"mac"`
	CreatedBy     string    `json:"createdBy,omitempty"`
	Privileged    bool      `json:"privileged,omitempty"`
}

type State struct {
	Version   int                 `json:"version"`
	Sandboxes map[string]*Sandbox `json:"sandboxes"`
}
