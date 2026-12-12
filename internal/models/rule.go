package models

type Rule struct {
	ThingID  int    `yaml:"thing_id"`
	Operator string `yaml:"operator"`
	Value    int    `yaml:"value"`
	Packets  int    `yaml:"packets"`
}

type RuleResult struct {
	ID     int    `bson:"id"`
	Status string `bson:"status"`
}
