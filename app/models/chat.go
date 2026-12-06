package models

import "github.com/goravel/framework/database/orm"

type Chat struct {
	orm.Model
	Question string
	Answer   string
	Ip       string
}
