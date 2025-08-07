package wallet

import (
	"example.com/airline-reservation/models"
	"gorm.io/gorm"
)

type walletrepository struct {
	db *gorm.DB
}

// CreateWalletTransaction implements WalletRepository.
func (w *walletrepository) CreateWalletTransaction(Transaction *models.WalletTransaction) error {
	if err := w.db.Create(Transaction).Error; err != nil {
		return err
	}
	return nil
}

// GetTransactionsByWallet implements WalletRepository.
func (w *walletrepository) GetTransactionsByWalletID(walletID uint) ([]*models.WalletTransaction, error) {
	var wallettransaction []*models.WalletTransaction

	if err := w.db.Where("WalletID = ?", walletID).Find(&wallettransaction).Error; err != nil {
		return nil, err
	}

	return wallettransaction, nil
}

// CreateWallet implements WalletRepository.
func (w *walletrepository) CreateWallet(wallet *models.Wallet) error {
	if err := w.db.Create(wallet).Error; err != nil {
		return err
	}
	return nil
}

// GetWalletByUserID implements WalletRepository.
func (w *walletrepository) GetWalletByUserID(UserId uint) (*models.Wallet, error) {
	var wallet *models.Wallet

	if err := w.db.Where("UserId = ?", UserId).Find(&wallet).Error; err != nil {
		return nil, err
	}

	return wallet, nil
}

// UpdateWalletBalance implements WalletRepository.
func (w *walletrepository) UpdateWalletBalance(wallet *models.Wallet) error {
	var existingWallet models.Wallet
	if err := w.db.First(&existingWallet, "ID = ?", wallet.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return err
		}
		return err
	}

	if err := w.db.Model(&existingWallet).Updates(wallet).Error; err != nil {
		return err
	}

	return nil
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletrepository{db}
}
