package main

// JobProfile is the result schema for understanding a user's job.
type JobProfile struct {
	JobTitle         string   `json:"job_title"`
	Responsibilities []string `json:"responsibilities"`
	Skills           []string `json:"skills"`
	Industry         string   `json:"industry"`
	Experience       string   `json:"experience"`
}

// BusinessProfile is the result schema for building a social media marketing strategy.
type BusinessProfile struct {
	BusinessName   string   `json:"business_name"`
	Industry       string   `json:"industry"`
	TargetAudience string   `json:"target_audience"`
	Products       []string `json:"products"`
	UniqueValue    string   `json:"unique_value"`
	Goals          []string `json:"goals"`
}

// AppIdea is the result schema for capturing a new business application idea
// with enough detail to produce a technical design document.
type AppIdea struct {
	AppName          string   `json:"app_name" jsonschema:"description=Working name for the application"`
	ProblemStatement string   `json:"problem_statement" jsonschema:"description=Clear description of the problem being solved"`
	CurrentPainPoint string   `json:"current_pain_point" jsonschema:"description=How the problem is handled today and why that is painful"`
	TargetUsers      string   `json:"target_users" jsonschema:"description=Who will use the application and their roles"`
	EstimatedUsers   string   `json:"estimated_users" jsonschema:"description=Expected number of users (e.g. 10-50 internal or 10k+ public)"`
	CoreFeatures     []string `json:"core_features" jsonschema:"description=Must-have features for an MVP"`
	NiceToHave       []string `json:"nice_to_have" jsonschema:"description=Features that are desired but not critical for launch"`
	Integrations     []string `json:"integrations" jsonschema:"description=External systems or APIs the app must integrate with"`
	DataSensitivity  string   `json:"data_sensitivity" jsonschema:"description=Type and sensitivity level of data handled (e.g. public, internal, PII, financial)"`
	DeploymentModel  string   `json:"deployment_model" jsonschema:"description=Where the app should run (cloud SaaS, on-prem, hybrid, etc.)"`
	SuccessCriteria  string   `json:"success_criteria" jsonschema:"description=How success will be measured after launch"`
	Timeline         string   `json:"timeline" jsonschema:"description=Desired timeline or deadline for the first version"`
	Constraints      []string `json:"constraints" jsonschema:"description=Known constraints such as budget, tech stack mandates, or compliance requirements"`
}

// GenericResult is a flexible result schema for custom goals.
type GenericResult struct {
	Findings map[string]any `json:"findings"`
}

// Preset holds a named goal configuration with its result schema.
type Preset struct {
	Name         string
	Description  string
	ResultSchema any
}

// Model holds a model ID and display name for the model switcher.
type Model struct {
	ID   string
	Name string
}

// Models contains the available LLM models for the demo UI.
var Models = []Model{
	{ID: "openai/gpt-oss-120b:nitro", Name: "GPT-OSS 120B"},
	{ID: "nvidia/nemotron-3-nano-30b-a3b", Name: "Nemotron 3 Nano 30B"},
	{ID: "anthropic/claude-haiku-4.5", Name: "Claude Haiku 4.5"},
}

// Presets contains the built-in goal presets available in the demo UI.
var Presets = []Preset{
	{
		Name:         "App Idea Discovery",
		Description:  "Understand a new business application idea in depth -- the problem it solves, who it is for, current pain points, expected scale, core and nice-to-have features, integrations, data sensitivity, deployment preferences, success criteria, timeline, and constraints. The output should contain enough detail to produce a technical design document.",
		ResultSchema: AppIdea{},
	},
	{
		Name:         "Job Profile",
		Description:  "Understanding the actual job of the user -- their title, responsibilities, required skills, industry, and experience level",
		ResultSchema: JobProfile{},
	},
	{
		Name:         "Social Media Marketing Strategy",
		Description:  "Business description for building a social media marketing strategy -- company info, target audience, products, unique value proposition, and marketing goals",
		ResultSchema: BusinessProfile{},
	},
}
