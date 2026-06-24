package copyhelper

import "github.com/jinzhu/copier"

type modelConverter struct {
}

type ModelConverter interface {
	FromModel(to interface{}, from interface{})
	ToModel(to interface{}, from interface{})
}

func NewModelConverter() ModelConverter {
	return &modelConverter{}
}

func (d *modelConverter) FromModel(to interface{}, from interface{}) {
	_ = copier.Copy(to, from)
}

func (d *modelConverter) ToModel(to interface{}, from interface{}) {
	_ = copier.Copy(to, from)
}
