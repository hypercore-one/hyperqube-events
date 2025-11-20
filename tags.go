package events

const (
	KindHyperSignal = 33321
	KindActionAck   = 3333
)

const (
	TagD          = "d"
	TagVersion    = "version"
	TagHash       = "hash"
	TagNetwork    = "network"
	TagAction     = "action"
	TagGenesisURL = "genesis_url"
	TagRequiredBy = "required_by"
	TagA          = "a"
	TagP          = "p"
	TagStatus     = "status"
	TagNodeID     = "node_id"
	TagActionAt   = "action_at"
	TagError      = "error"
)

const (
	ActionUpgrade = "upgrade"
	ActionReboot  = "reboot"
)

const (
	StatusSuccess = "success"
	StatusFailure = "failure"
)

const (
	IdentifierHyperqube = "hyperqube"
)
