package parser

import (
	"crypto/sha1"
	"fmt"
	"strconv"
)

type TorrentMeta struct {
	Announce     string
	CreatedBy    string
	Comment      string
	CreationDate int
	Info         TorrentInfo
	InfoHash     []byte
}

type TorrentInfo struct {
	Name        string
	PieceLength int
	Pieces      []byte
	Files       []TorrentFile
	Length      int
}
type TorrentFile struct {
	Length int
	Path   []string
}

func ParseTorrent(data []byte) (TorrentMeta, error) {
	meta := TorrentMeta{}
	raw_data, _, err := Decode(data)
	if err != nil {
		return meta, err
	}
	m, ok := raw_data.(map[string]interface{})
	if !ok {
		return meta, fmt.Errorf("Bencode is not a dict")
	}
	getString := func(mp map[string]interface{}, key string) string {
		if v, ok := mp[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	getInt := func(mp map[string]interface{}, key string) int {
		if v, ok := mp[key]; ok {
			if s, ok := v.(int); ok {
				return s
			}
		}
		return -1
	}
	meta.Announce = getString(m, "announce")
	meta.Comment = getString(m, "comment")
	meta.CreatedBy = getString(m, "created by")
	meta.CreationDate = getInt(m, "creation date")
	rInfo, ok := m["info"]
	if !ok {
		return meta, fmt.Errorf("Torrent info not found")
	}
	infoMap, ok := rInfo.(map[string]interface{})
	if !ok {
		return meta, fmt.Errorf("cannot parse info dict")
	}
	info, err := parseTorrentInfo(infoMap)
	if err != nil {
		return meta, err
	}
	meta.Info = info

	infoStart := locateInfoDict(data)
	if infoStart < 0 {
		return meta, fmt.Errorf("info dictionary not found")
	}
	ir := data[infoStart:]
	_, consumed, err := Decode(ir)
	if err != nil {
		return meta, err
	}
	rawInfo := ir[:consumed]
	sum := sha1.Sum(rawInfo)
	meta.InfoHash = append([]byte(nil), sum[:]...)
	return meta, nil
}

func parseTorrentInfo(data map[string]interface{}) (TorrentInfo, error) {
	ti := TorrentInfo{}
	if name, ok := data["name"].(string); ok {
		ti.Name = name
	}
	if pl, ok := data["piece length"].(int); ok {
		ti.PieceLength = pl
	}
	if p, ok := data["pieces"].(string); ok {
		ti.Pieces = []byte(p)
	}
	if files, ok := data["files"].([]interface{}); ok && len(files) > 0 {
		ti.Files = parseFile(files)
		total := 0
		for _, f := range ti.Files {
			total += f.Length
		}
		ti.Length = total
	} else if length, ok := data["length"].(int); ok {
		ti.Length = length
		ti.Files = []TorrentFile{
			{
				Length: length,
				Path:   []string{ti.Name},
			},
		}
	}
	return ti, nil
}
func parseFile(files []interface{}) []TorrentFile {
	var rf []TorrentFile
	for _, file := range files {
		r, ok := file.(map[string]interface{})
		if ok {
			f := TorrentFile{}
			paths, ok := r["path"].([]interface{})
			if ok {
				for _, path := range paths {
					if p, ok := path.(string); ok {
						f.Path = append(f.Path, p)
					}
				}
			}
			if length, ok := r["length"].(int); ok {
				f.Length = length
			}
			rf = append(rf, f)
		}
	}
	return rf
}
func Decode(s []byte) (interface{}, int, error) {
	switch fc := s[0]; {
	case fc == 'i':
		return decodeInteger(s)
	case fc >= '0' && fc <= '9':
		return decodeString(s)
	case fc == 'l':
		return decodeList(s)
	case fc == 'd':
		return decodeDict(s)
	}

	return nil, 0, nil
}
func firstByte(s []byte, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func locateInfoDict(s []byte) int {
	tar := []byte("4:info")
	for i := 0; i <= len(s)-len(tar); i++ {
		if string(s[i:i+len(tar)]) == string(tar) {
			return i + len(tar)
		}
	}
	return -1
}

func decodeString(s []byte) (string, int, error) {
	if s == nil {
		return "", 0, fmt.Errorf("No content found")
	}
	delim := firstByte(s, ':')
	l, err := strconv.Atoi(string(s[:delim]))
	if err != nil {
		return "", 0, err
	}
	return string(s[delim+1 : delim+l+1]), delim + l + 1, nil
}

func decodeInteger(s []byte) (int, int, error) {
	if s == nil {
		return 0, 0, fmt.Errorf("No content found")
	}
	if s[0] != 'i' {
		return 0, 0, fmt.Errorf("cannot parse integer")
	}
	end := 0
	for i := 0; i < len(s); i++ {
		if s[i] == 'e' {
			end = i
			break
		}
	}
	i, err := strconv.Atoi(string(s[1:end]))
	if err != nil {
		return 0, 0, err
	}
	return i, end + 1, nil
}

func decodeList(ip []byte) (interface{}, int, error) {
	s := ip
	if s[0] != 'l' {
		return nil, 0, fmt.Errorf("cannot parse list")
	}
	totalconsumed := 1
	s = s[1:]
	var result []interface{}
	for {
		r, consumed, err := Decode(s)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, r)
		totalconsumed += consumed
		s = s[consumed:]
		if s[0] == 'e' {
			totalconsumed += 1
			break
		}
	}
	return result, totalconsumed, nil
}
func decodeDict(ip []byte) (interface{}, int, error) {
	s := ip
	if s[0] != 'd' {
		return nil, 0, fmt.Errorf("cannot parse dictionary")
	}
	totalconsumed := 1
	s = s[1:]
	result := make(map[string]interface{})
	for {
		key, consumed, err := decodeString(s)
		if err != nil {
			return nil, 0, err
		}
		totalconsumed += consumed
		s = s[consumed:]
		val, consumed, err := Decode(s)
		if err != nil {
			return nil, 0, err
		}
		result[key] = val
		totalconsumed += consumed
		s = s[consumed:]
		if s[0] == 'e' {
			totalconsumed += 1
			break
		}
	}
	return result, totalconsumed, nil
}
