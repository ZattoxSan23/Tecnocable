package main

func runStartupMigration(mode string, migrate func() error) error {
	if mode == "job" {
		return nil
	}
	return migrate()
}
