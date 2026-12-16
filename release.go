package main

func versionAndPublish(version string, commit bool, tag bool, opts *Opts) error {
	ver, prod, log, err := createVersion(version, commit, tag, opts)
	if err != nil {
		return err
	}
	if ver != "" {
		return doPublish(ver, prod, log, opts)
	}
	return nil
}
