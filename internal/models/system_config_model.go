package models

type SystemConfig struct {
	Replica struct {
		MaxReplica int `yaml:"max_replica"`
	} `yaml:"replica"`

	LoadBalance struct {
		Method string `yaml:"method"`
	} `yaml:"load_balance"`

	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`

	Cluster struct {
		BasePath  string `yaml:"base_path"`
		PrimaryDB string `yaml:"primary_db"`
	} `yaml:"cluster"`

	Logs struct {
		Dir string `yaml:"dir"`
	} `yaml:"logs"`
}
