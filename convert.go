package gormx

import (
	"github.com/kr0106686/pkg/gormx/entity/v1"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

// / ProtoToGormModel converts proto.GormModel into gorm.Model
func GormModelToProto(m gorm.Model) *entity.GormModel {
	var deletedAt *timestamppb.Timestamp
	if m.DeletedAt.Valid {
		deletedAt = timestamppb.New(m.DeletedAt.Time)
	}

	return &entity.GormModel{
		Id:        uint64(m.ID),
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
		DeletedAt: deletedAt,
	}
}

// / ProtoToGormModel converts proto.GormModel into gorm.Model
func ProtoToGormModel(p *entity.GormModel) gorm.Model {
	var deletedAt gorm.DeletedAt
	if p.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{
			Time:  p.DeletedAt.AsTime(),
			Valid: true,
		}
	}

	return gorm.Model{
		ID:        uint(p.Id),
		CreatedAt: p.CreatedAt.AsTime(),
		UpdatedAt: p.UpdatedAt.AsTime(),
		DeletedAt: deletedAt,
	}
}
