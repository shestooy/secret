package repository

import (
	"secret/internal/config"
	"secret/internal/models"
	"secret/internal/utils"
)

type Repository interface {
	Get() *models.DashBoardData
}

func NewRepository(cfg *config.Config) (Repository, error) {
	data, etc, err := utils.InitDataset(cfg.FilePath)
	if err != nil {
		return nil, err
	}
	return &UserRepository{
		dataRaw: data,
		etcData: etc,
	}, err
}

type UserRepository struct {
	dataRaw map[string]*models.Record
	etcData map[string][]string
}

func (u *UserRepository) Get() *models.DashBoardData {
	return &models.DashBoardData{
		DataRaw: u.dataRaw,
		EtcData: u.etcData,
	}
}
