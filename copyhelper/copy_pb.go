package copyhelper

import (
	"time"

	"github.com/jinzhu/copier"
)

type pbConverter struct {
}

// NOTE: if func Converters throw error, it will stop copy for all fields after that field
type PbConverter interface {
	FromPb(to interface{}, from interface{})
	ToPb(to interface{}, from interface{})
}

func NewPbConverter() PbConverter {
	return &pbConverter{}
}

func (d *pbConverter) FromPb(to interface{}, from interface{}) {
	opt := copier.Option{
		Converters: []copier.TypeConverter{
			{
				SrcType: copier.String,
				DstType: &time.Time{},
				Fn: func(src interface{}) (interface{}, error) {
					s, ok := src.(string)
					if !ok {
						return src, nil
					}
					if s == "" {
						return (*time.Time)(nil), nil
					}
					t, err := time.Parse(time.RFC3339, s)
					if err != nil {
						return nil, err
					}
					return &t, nil
				},
			},
			{
				SrcType: copier.String,
				DstType: time.Time{},
				Fn: func(src interface{}) (interface{}, error) {
					s, ok := src.(string)
					if !ok {
						return src, nil
					}
					if s == "" {
						return time.Time{}, nil
					}
					return time.Parse(time.RFC3339, s)
				},
			},
		},
	}
	_ = copier.CopyWithOption(to, from, opt)
}

func (d *pbConverter) ToPb(to interface{}, from interface{}) {
	opt := copier.Option{
		Converters: []copier.TypeConverter{
			{
				SrcType: time.Time{},
				DstType: copier.String,
				Fn: func(src interface{}) (interface{}, error) {
					s, ok := src.(time.Time)
					if !ok {
						return src, nil
					}

					if s.IsZero() {
						return "", nil
					}
					return s.Format(time.RFC3339), nil
				},
			},
			{
				SrcType: &time.Time{},
				DstType: copier.String,
				Fn: func(src interface{}) (interface{}, error) {
					s, ok := src.(*time.Time)
					if !ok {
						return src, nil
					}

					if s == nil || s.IsZero() {
						return "", nil
					}
					return s.Format(time.RFC3339), nil
				},
			},
		},
	}
	_ = copier.CopyWithOption(to, from, opt)
}
