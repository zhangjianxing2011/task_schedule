package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"

	"github.com/google/uuid"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

type TotpService struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewTotpService(db *gorm.DB, cfg *config.Config) *TotpService {
	return &TotpService{
		db:  db,
		cfg: cfg,
	}
}

type CreateTotpRequest struct {
	Name         string `json:"name" binding:"required"`
	Issuer       string `json:"issuer"`
	Remark       string `json:"remark"`
	Secret       string `json:"secret"` // Base32 or otpauth:// URI
	Algorithm    string `json:"algorithm"`
	Digits       int    `json:"digits"`
	Period       int    `json:"period"`
	ShareEnabled bool   `json:"shareEnabled"`
}

type UpdateTotpRequest struct {
	Name         string `json:"name" binding:"required"`
	Issuer       string `json:"issuer"`
	Remark       string `json:"remark"`
	Algorithm    string `json:"algorithm"`
	Digits       int    `json:"digits"`
	Period       int    `json:"period"`
	ShareEnabled *bool  `json:"shareEnabled"`
}

type ImportGoogleAuthRequest struct {
	MigrationURI string `json:"migrationUri" binding:"required"`
}

type TotpAccountItemResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	Issuer       string    `json:"issuer"`
	Remark       string    `json:"remark"`
	Algorithm    string    `json:"algorithm"`
	Digits       int       `json:"digits"`
	Period       int       `json:"period"`
	ShareToken   string    `json:"shareToken"`
	ShareEnabled bool      `json:"shareEnabled"`
	CurrentCode  string    `json:"currentCode"`
	Remaining    int       `json:"remaining"`
	CreatedAt    time.Time `json:"createdAt"`
}

type PublicTotpResponse struct {
	Name      string `json:"name"`
	Issuer    string `json:"issuer"`
	Remark    string `json:"remark"`
	Code      string `json:"code"`
	Remaining int    `json:"remaining"`
	Period    int    `json:"period"`
}

// AES-256 Key helper
func (s *TotpService) getAESKey() []byte {
	k := s.cfg.TOTP.EncryptKey
	if len(k) == 32 {
		return []byte(k)
	}
	hash := sha256.Sum256([]byte(k))
	return hash[:]
}

func (s *TotpService) Encrypt(plaintext string) (string, error) {
	key := s.getAESKey()
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ciphertext), nil
}

func (s *TotpService) Decrypt(ciphertextHex string) (string, error) {
	key := s.getAESKey()
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, actualCiphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// GenerateCode calculates current TOTP code and remaining seconds in period
func (s *TotpService) GenerateCode(account *model.TotpAccount) (string, int, error) {
	secret, err := s.Decrypt(account.Secret)
	if err != nil {
		return "", 0, fmt.Errorf("解密密钥失败: %w", err)
	}

	// Normalize secret (clean spaces and uppercase)
	secret = strings.ToUpper(strings.ReplaceAll(secret, " ", ""))

	period := account.Period
	if period <= 0 {
		period = 60
	}
	digits := account.Digits
	if digits <= 0 {
		digits = 6
	}

	var alg otp.Algorithm
	switch strings.ToUpper(account.Algorithm) {
	case "SHA256":
		alg = otp.AlgorithmSHA256
	case "SHA512":
		alg = otp.AlgorithmSHA512
	default:
		alg = otp.AlgorithmSHA1
	}

	var otpDigits otp.Digits
	if digits == 8 {
		otpDigits = otp.DigitsEight
	} else {
		otpDigits = otp.DigitsSix
	}

	code, err := totp.GenerateCodeCustom(secret, time.Now(), totp.ValidateOpts{
		Period:    uint(period),
		Digits:    otpDigits,
		Algorithm: alg,
	})
	if err != nil {
		return "", 0, fmt.Errorf("生成验证码失败: %w", err)
	}

	nowUnix := time.Now().Unix()
	remaining := period - int(nowUnix%int64(period))

	return code, remaining, nil
}

// Create handles creating a single TOTP account manually or from otpauth:// URI
func (s *TotpService) Create(userID uint, req *CreateTotpRequest) (*model.TotpAccount, error) {
	secret := strings.TrimSpace(req.Secret)
	name := strings.TrimSpace(req.Name)
	issuer := strings.TrimSpace(req.Issuer)
	algorithm := req.Algorithm
	digits := req.Digits
	period := req.Period

	// Check if secret is an otpauth:// URI
	if strings.HasPrefix(secret, "otpauth://") {
		parsedKey, err := otp.NewKeyFromURL(secret)
		if err != nil {
			return nil, fmt.Errorf("解析 otpauth URI 失败: %w", err)
		}
		secret = parsedKey.Secret()
		if name == "" {
			name = parsedKey.AccountName()
		}
		if issuer == "" {
			issuer = parsedKey.Issuer()
		}
		if digits <= 0 {
			digits = 6
		}
		if period <= 0 {
			period = int(parsedKey.Period())
		}
		if algorithm == "" {
			algorithm = "SHA1"
		}
	}

	if secret == "" {
		return nil, errors.New("密钥不能为空")
	}

	// Validate Base32 secret
	cleanSecret := strings.ToUpper(strings.ReplaceAll(secret, " ", ""))
	if _, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(cleanSecret); err != nil {
		if _, errPad := base32.StdEncoding.DecodeString(cleanSecret); errPad != nil {
			return nil, errors.New("无效的 Base32 密钥格式")
		}
	}

	if algorithm == "" {
		algorithm = "SHA1"
	}
	if digits <= 0 {
		digits = 6
	}
	if period <= 0 {
		period = 60
	}

	encryptedSecret, err := s.Encrypt(cleanSecret)
	if err != nil {
		return nil, fmt.Errorf("密钥加密失败: %w", err)
	}

	item := model.TotpAccount{
		UserID:       userID,
		Name:         name,
		Issuer:       issuer,
		Remark:       strings.TrimSpace(req.Remark),
		Secret:       encryptedSecret,
		Algorithm:    strings.ToUpper(algorithm),
		Digits:       digits,
		Period:       period,
		ShareToken:   uuid.New().String(),
		ShareEnabled: req.ShareEnabled,
	}

	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

// Update updates an existing TOTP account's metadata
func (s *TotpService) Update(userID, id uint, req *UpdateTotpRequest) (*model.TotpAccount, error) {
	var account model.TotpAccount
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&account).Error; err != nil {
		return nil, errors.New("验证器记录不存在")
	}

	if strings.TrimSpace(req.Name) != "" {
		account.Name = strings.TrimSpace(req.Name)
	}
	account.Issuer = strings.TrimSpace(req.Issuer)
	account.Remark = strings.TrimSpace(req.Remark)
	if req.Digits > 0 {
		account.Digits = req.Digits
	}
	if req.Period > 0 {
		account.Period = req.Period
	}
	if req.Algorithm != "" {
		account.Algorithm = strings.ToUpper(req.Algorithm)
	}
	if req.ShareEnabled != nil {
		account.ShareEnabled = *req.ShareEnabled
	}

	if err := s.db.Save(&account).Error; err != nil {
		return nil, err
	}

	return &account, nil
}

// List returns all TOTP accounts for user with live codes
func (s *TotpService) List(userID uint) ([]TotpAccountItemResponse, error) {
	var accounts []model.TotpAccount
	if err := s.db.Where("user_id = ?", userID).Order("id DESC").Find(&accounts).Error; err != nil {
		return nil, err
	}

	result := make([]TotpAccountItemResponse, 0, len(accounts))
	for _, acc := range accounts {
		code, rem, _ := s.GenerateCode(&acc)
		result = append(result, TotpAccountItemResponse{
			ID:           acc.ID,
			Name:         acc.Name,
			Issuer:       acc.Issuer,
			Remark:       acc.Remark,
			Algorithm:    acc.Algorithm,
			Digits:       acc.Digits,
			Period:       acc.Period,
			ShareToken:   acc.ShareToken,
			ShareEnabled: acc.ShareEnabled,
			CurrentCode:  code,
			Remaining:    rem,
			CreatedAt:    acc.CreatedAt,
		})
	}

	return result, nil
}

// GetPublicCode looks up code by shareToken without authentication
func (s *TotpService) GetPublicCode(shareToken string) (*PublicTotpResponse, error) {
	var account model.TotpAccount
	if err := s.db.Where("share_token = ?", shareToken).First(&account).Error; err != nil {
		return nil, errors.New("链接无效或不存在")
	}

	if !account.ShareEnabled {
		return nil, errors.New("该验证码已关闭公开分享")
	}

	code, remaining, err := s.GenerateCode(&account)
	if err != nil {
		return nil, errors.New("生成验证码失败")
	}

	return &PublicTotpResponse{
		Name:      account.Name,
		Issuer:    account.Issuer,
		Remark:    account.Remark,
		Code:      code,
		Remaining: remaining,
		Period:    account.Period,
	}, nil
}

func (s *TotpService) ToggleShare(userID, id uint, enabled bool) (*model.TotpAccount, error) {
	var account model.TotpAccount
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&account).Error; err != nil {
		return nil, errors.New("验证器记录不存在")
	}

	account.ShareEnabled = enabled
	if err := s.db.Save(&account).Error; err != nil {
		return nil, err
	}

	return &account, nil
}

func (s *TotpService) RegenerateShareToken(userID, id uint) (string, error) {
	var account model.TotpAccount
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&account).Error; err != nil {
		return "", errors.New("验证器记录不存在")
	}

	newToken := uuid.New().String()
	account.ShareToken = newToken
	if err := s.db.Save(&account).Error; err != nil {
		return "", err
	}

	return newToken, nil
}

func (s *TotpService) Delete(userID, id uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.TotpAccount{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("验证器记录不存在")
	}
	return nil
}

// ImportGoogleAuth parses Google Authenticator migration payload
func (s *TotpService) ImportGoogleAuth(userID uint, migrationURI string) ([]TotpAccountItemResponse, error) {
	uri := strings.TrimSpace(migrationURI)
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("无效的迁移链接: %w", err)
	}

	dataParam := u.Query().Get("data")
	if dataParam == "" {
		return nil, errors.New("缺少 data 参数")
	}

	// Base64 decode (URL or Std)
	rawBytes, err := base64.StdEncoding.DecodeString(dataParam)
	if err != nil {
		rawBytes, err = base64.URLEncoding.DecodeString(dataParam)
		if err != nil {
			return nil, fmt.Errorf("Base64 解码失败: %w", err)
		}
	}

	// Decode Protobuf wire format directly
	items, err := parseGoogleAuthProtobuf(rawBytes)
	if err != nil {
		return nil, fmt.Errorf("解析 Google Authenticator 数据失败: %w", err)
	}

	var createdAccounts []TotpAccountItemResponse
	for _, item := range items {
		// Convert binary secret to standard base32
		b32Secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(item.Secret)
		encryptedSecret, err := s.Encrypt(b32Secret)
		if err != nil {
			continue
		}

		acc := model.TotpAccount{
			UserID:       userID,
			Name:         item.Name,
			Issuer:       item.Issuer,
			Secret:       encryptedSecret,
			Algorithm:    item.Algorithm,
			Digits:       item.Digits,
			Period:       30,
			ShareToken:   uuid.New().String(),
			ShareEnabled: false,
		}

		if err := s.db.Create(&acc).Error; err == nil {
			code, rem, _ := s.GenerateCode(&acc)
			createdAccounts = append(createdAccounts, TotpAccountItemResponse{
				ID:           acc.ID,
				Name:         acc.Name,
				Issuer:       acc.Issuer,
				Remark:       acc.Remark,
				Algorithm:    acc.Algorithm,
				Digits:       acc.Digits,
				Period:       acc.Period,
				ShareToken:   acc.ShareToken,
				ShareEnabled: acc.ShareEnabled,
				CurrentCode:  code,
				Remaining:    rem,
				CreatedAt:    acc.CreatedAt,
			})
		}
	}

	return createdAccounts, nil
}

// Protobuf wire-format parser for Google Authenticator Migration payload
type parsedOtpItem struct {
	Secret    []byte
	Name      string
	Issuer    string
	Algorithm string
	Digits    int
	Type      int
}

func parseGoogleAuthProtobuf(data []byte) ([]parsedOtpItem, error) {
	var items []parsedOtpItem
	offset := 0

	for offset < len(data) {
		tag, n := readVarint(data[offset:])
		if n <= 0 {
			break
		}
		offset += n
		fieldNum := tag >> 3
		wireType := int(tag & 0x07)

		if wireType == 2 { // Length-delimited
			length, ln := readVarint(data[offset:])
			if ln <= 0 || offset+ln+int(length) > len(data) {
				break
			}
			offset += ln
			fieldBytes := data[offset : offset+int(length)]
			offset += int(length)

			if fieldNum == 1 { // otp_parameters
				item := parseOtpParameterMessage(fieldBytes)
				if len(item.Secret) > 0 {
					items = append(items, item)
				}
			}
		} else if wireType == 0 { // Varint
			_, n := readVarint(data[offset:])
			if n <= 0 {
				break
			}
			offset += n
		} else {
			// Skip unsupported wire type
			break
		}
	}

	return items, nil
}

func parseOtpParameterMessage(data []byte) parsedOtpItem {
	item := parsedOtpItem{
		Algorithm: "SHA1",
		Digits:    6,
	}
	offset := 0

	for offset < len(data) {
		tag, n := readVarint(data[offset:])
		if n <= 0 {
			break
		}
		offset += n
		fieldNum := tag >> 3
		wireType := int(tag & 0x07)

		if wireType == 2 { // bytes or string
			length, ln := readVarint(data[offset:])
			if ln <= 0 || offset+ln+int(length) > len(data) {
				break
			}
			offset += ln
			val := data[offset : offset+int(length)]
			offset += int(length)

			switch fieldNum {
			case 1:
				item.Secret = val
			case 2:
				item.Name = string(val)
			case 3:
				item.Issuer = string(val)
			}
		} else if wireType == 0 { // varint
			val, vn := readVarint(data[offset:])
			if vn <= 0 {
				break
			}
			offset += vn

			switch fieldNum {
			case 4: // Algorithm
				switch val {
				case 2:
					item.Algorithm = "SHA256"
				case 3:
					item.Algorithm = "SHA512"
				default:
					item.Algorithm = "SHA1"
				}
			case 5: // Digits
				if val == 2 {
					item.Digits = 8
				} else {
					item.Digits = 6
				}
			case 6: // Type
				item.Type = int(val)
			}
		} else {
			break
		}
	}

	if item.Issuer == "" && strings.Contains(item.Name, ":") {
		parts := strings.SplitN(item.Name, ":", 2)
		item.Issuer = strings.TrimSpace(parts[0])
		item.Name = strings.TrimSpace(parts[1])
	}

	return item
}

func readVarint(data []byte) (uint64, int) {
	var val uint64
	var shift uint
	for i, b := range data {
		val |= uint64(b&0x7F) << shift
		if (b & 0x80) == 0 {
			return val, i + 1
		}
		shift += 7
		if shift >= 64 {
			return 0, 0
		}
	}
	return 0, 0
}
