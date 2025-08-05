package mysql

import (
	"QuestionGame/entity"
	"fmt"
)

func (d *DB) IsPhoneNumberUnique(phone string) (bool, error) {
	panic("implement me!!!!!")
}

func (d *DB) Register(u entity.User) (entity.User, error) {
	res, err := d.db.Exec(`insert into users(name , phone_number) values (? , ?) `, u.Name, u.PhoneNumber)
	if err != nil {
		return entity.User{}, fmt.Errorf("cant execute command %w", err)
	}
	id, _ := res.LastInsertId()
	u.ID = uint(id)
	return u, nil
}
