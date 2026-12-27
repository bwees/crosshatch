package repositories

import (
	"context"

	"crosshatch/internal/database/models"
	"crosshatch/internal/dtos"

	"gorm.io/gorm"
)

type PrinterRepository struct {
	db *gorm.DB
}

func (r *PrinterRepository) GetPrinters(ctx context.Context) ([]models.Printer, error) {
	printers := []models.Printer{}

	err := r.db.WithContext(ctx).Find(&printers).Error
	if err != nil {
		return []models.Printer{}, err
	}

	return printers, nil
}

func (r *PrinterRepository) GetPrinterBySerial(ctx context.Context, serial string) (*models.Printer, error) {
	printer := models.Printer{}

	err := r.db.WithContext(ctx).First(&printer, "serial = ?", serial).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return &printer, nil
}

func (r *PrinterRepository) CreatePrinter(ctx context.Context, dto dtos.CreatePrinterDto) (*models.Printer, error) {
	printer := models.Printer{
		Serial:     dto.Serial,
		Name:       dto.Name,
		HostIP:     dto.HostIP,
		AccessCode: dto.AccessCode,
	}

	if err := r.db.WithContext(ctx).Create(&printer).Error; err != nil {
		return nil, err
	}

	return &printer, nil
}

func (r *PrinterRepository) UpdatePrinter(ctx context.Context, dto dtos.UpdatePrinterDto) (*models.Printer, error) {
	updates := map[string]interface{}{}
	if dto.Name != nil {
		updates["name"] = *dto.Name
	}
	if dto.HostIP != nil {
		updates["host_ip"] = *dto.HostIP
	}
	if dto.AccessCode != nil {
		updates["access_code"] = *dto.AccessCode
	}

	if len(updates) > 0 {
		err := r.db.WithContext(ctx).Model(&models.Printer{}).Where("serial = ?", dto.Serial).Updates(updates).Error
		if err != nil {
			return nil, err
		}
	}

	return r.GetPrinterBySerial(ctx, dto.Serial)
}

func (r *PrinterRepository) DeletePrinter(ctx context.Context, serial string) error {
	return r.db.WithContext(ctx).Delete(&models.Printer{}, "serial = ?", serial).Error
}

func NewPrinterRepository(db *gorm.DB) *PrinterRepository {
	return &PrinterRepository{db: db}
}
