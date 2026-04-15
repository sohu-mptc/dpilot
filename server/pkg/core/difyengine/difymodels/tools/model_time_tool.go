package tools

type TimeToolParameters struct {
	Localtime *Localtime `json:"localtime"`
	Timezone  *Timezone  `json:"timezone"`
}

type TimeToolConfigurations struct {
	Format   string `json:"format"`
	Timezone string `json:"timezone"`
}

type Localtime struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}
type Timezone struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}
