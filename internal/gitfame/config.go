package gitfame

type Config struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Format       string

	Extensions []string
	Languages  []string
	Exclude    []string
	RestrictTo []string

	ShowProgress bool
}
