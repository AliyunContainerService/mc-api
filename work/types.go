package work

type ComponentReplica struct {
	Name     string `json:"name"`
	Replicas int32  `json:"replicas,omitempty"`
}
