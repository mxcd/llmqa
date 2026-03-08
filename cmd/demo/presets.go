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

// Presets contains the built-in goal presets available in the demo UI.
var Presets = []Preset{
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
