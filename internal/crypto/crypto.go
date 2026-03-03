package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
)

const (
	pkcs5SaltLen = 8
	aes256KeyLen = 32
)

// CookieData 存储的Cookie数据结构
type CookieData struct {
	CookieData       map[string]interface{} `json:"cookie_data"`
	LocalStorageData map[string]interface{} `json:"local_storage_data"`
}

// Decrypt 解密数据
// crypto_type: legacy 或 aes-128-cbc-fixed
func Decrypt(uuid, encrypted, password, cryptoType string) (*CookieData, error) {
	if cryptoType == "aes-128-cbc-fixed" {
		return decryptAes128CbcFixed(uuid, encrypted, password)
	}
	return decryptLegacy(uuid, encrypted, password)
}

// decryptLegacy 使用 legacy 算法解密 (CryptoJS 默认格式)
func decryptLegacy(uuid, encrypted, password string) (*CookieData, error) {
	keyPassword := md5String(uuid, "-", password)[:16]
	decrypted, err := decryptCryptoJsAesMsg(keyPassword, encrypted)
	if err != nil {
		return nil, fmt.Errorf("decrypt failed: %v", err)
	}

	var data CookieData
	if err := json.Unmarshal(decrypted, &data); err != nil {
		return nil, fmt.Errorf("json parse failed: %v", err)
	}
	return &data, nil
}

// decryptAes128CbcFixed 使用 AES-128-CBC 固定 IV 解密
func decryptAes128CbcFixed(uuid, encrypted, password string) (*CookieData, error) {
	hash := md5String(uuid, "-", password)
	key := hash[:16]

	// 解码 base64
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, fmt.Errorf("base64 decode failed: %v", err)
	}

	// 使用固定 IV (16个0)
	iv := make([]byte, 16)

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return nil, fmt.Errorf("create cipher failed: %v", err)
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	decrypted := make([]byte, len(ciphertext))
	mode.CryptBlocks(decrypted, ciphertext)

	// 去除 PKCS7 填充
	decrypted, err = pkcs7strip(decrypted, aes.BlockSize)
	if err != nil {
		return nil, fmt.Errorf("pkcs7 strip failed: %v", err)
	}

	var data CookieData
	if err := json.Unmarshal(decrypted, &data); err != nil {
		return nil, fmt.Errorf("json parse failed: %v", err)
	}
	return &data, nil
}

// decryptCryptoJsAesMsg 解密 CryptoJS.AES.encrypt 加密的消息
// ciphertext 是 CryptoJS.AES.encrypt() 的结果，是 "Salted__" + [8字节随机盐] + [实际密文] 的 base64 编码
// 实际密文使用 Pkcs7 填充
// CryptoJS 使用 OpenSSL 兼容的 EVP_BytesToKey 从 (password, salt) 派生 (key, iv)
// 使用 md5 作为哈希类型，32/16 作为 key/block 长度
func decryptCryptoJsAesMsg(password string, ciphertext string) ([]byte, error) {
	const keylen = 32
	const blocklen = 16

	rawEncrypted, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("failed to base64 decode Encrypted: %v", err)
	}

	if len(rawEncrypted) < 17 || len(rawEncrypted)%blocklen != 0 || string(rawEncrypted[:8]) != "Salted__" {
		return nil, fmt.Errorf("invalid ciphertext")
	}

	salt := rawEncrypted[8:16]
	encrypted := rawEncrypted[16:]

	key, iv := bytesToKey(salt, []byte(password), md5.New(), keylen, blocklen)

	newCipher, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create aes cipher: %v", err)
	}

	cfbdec := cipher.NewCBCDecrypter(newCipher, iv)
	decrypted := make([]byte, len(encrypted))
	cfbdec.CryptBlocks(decrypted, encrypted)

	decrypted, err = pkcs7strip(decrypted, blocklen)
	if err != nil {
		return nil, fmt.Errorf("failed to strip pkcs7 paddings (password may be incorrect): %v", err)
	}

	return decrypted, nil
}

// bytesToKey 实现 OpenSSL EVP_BytesToKey 逻辑
func bytesToKey(salt, data []byte, h hash.Hash, keyLen, blockLen int) (key, iv []byte) {
	saltLen := len(salt)
	if saltLen > 0 && saltLen != pkcs5SaltLen {
		panic(fmt.Sprintf("Salt length is %d, expected %d", saltLen, pkcs5SaltLen))
	}

	var (
		concat   []byte
		lastHash []byte
		totalLen = keyLen + blockLen
	)

	for ; len(concat) < totalLen; h.Reset() {
		h.Write(append(lastHash, append(data, salt...)...))
		lastHash = h.Sum(nil)
		concat = append(concat, lastHash...)
	}

	return concat[:keyLen], concat[keyLen:totalLen]
}

// md5String 返回输入字符串的 MD5 十六进制哈希字符串（小写）
func md5String(inputs ...string) string {
	keyHash := md5.New()
	for _, str := range inputs {
		io.WriteString(keyHash, str)
	}
	return hex.EncodeToString(keyHash.Sum(nil))
}

// pkcs7strip 去除 pkcs7 填充
func pkcs7strip(data []byte, blockSize int) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, errors.New("pkcs7: Data is empty")
	}
	if length%blockSize != 0 {
		return nil, errors.New("pkcs7: Data is not block-aligned")
	}

	padLen := int(data[length-1])
	ref := bytes.Repeat([]byte{byte(padLen)}, padLen)

	if padLen > blockSize || padLen == 0 || !bytes.HasSuffix(data, ref) {
		return nil, errors.New("pkcs7: Invalid padding")
	}

	return data[:length-padLen], nil
}
