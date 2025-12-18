package config

// Pgsql struct for PostgreSQL configuration, embedding GeneralDB to reuse its fields.
type Pgsql struct {
	GeneralDB `yaml:",inline" mapstructure:",squash"`
}

// Dsn generates the data source name (DSN) string based on the configuration settings.
func (p *Pgsql) Dsn() string {
	// Construct the DSN string for connecting to the PostgreSQL database.
	return "host=" + p.Path + " user=" + p.Username + " password=" + p.Password + " dbname=" + p.Dbname + " port=" + p.Port + " " + p.Config
}

// LinkDsn generates a DSN string for a given database name.
func (p *Pgsql) LinkDsn(dbname string) string {
	// Construct the DSN string with a specific dbname for connecting to the PostgreSQL database.
	return "host=" + p.Path + " user=" + p.Username + " password=" + p.Password + " dbname=" + dbname + " port=" + p.Port + " " + p.Config
}

// GetLogMode retrieves the log mode setting.
func (m *Pgsql) GetLogMode() string {
	// Return the current log mode setting.
	return m.LogMode
}
