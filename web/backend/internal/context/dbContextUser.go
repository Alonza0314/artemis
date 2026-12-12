package context

// user storage, exposed to the processor through SystemContext

func (d *dbContext) CreateUser(u *UserRecord) error {
	return d.db.CreateUser(u)
}

func (d *dbContext) GetUserByID(id string) (*UserRecord, error) {
	return d.db.GetUserByID(id)
}

func (d *dbContext) GetUserByUsername(username string) (*UserRecord, error) {
	return d.db.GetUserByUsername(username)
}

func (d *dbContext) ListUsers() ([]*UserRecord, error) {
	return d.db.ListUsers()
}

func (d *dbContext) UpdateUser(id string, mutate func(u *UserRecord) error) (*UserRecord, error) {
	return d.db.UpdateUser(id, mutate)
}
