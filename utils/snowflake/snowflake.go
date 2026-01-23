package snowflake

import (
	"errors"
	"shoturl/config"
	"sync"
	"time"
)

const (
	timestampBits = 41
	machineIdBits = 10
	sequenceBits  = 12

	maxMachineId   = -1 ^ (-1 << machineIdBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	timestampShift = sequenceBits + machineIdBits
	machineIdShift = sequenceBits
)

type Snowflake struct {
	mutex         sync.Mutex
	lastTimestamp int64
	machineId     int64
	sequence      int64
}

var (
	ErrInvalidMachineId      = errors.New("invalid machine id")
	ErrorClockMovedBackwards = errors.New("clock moved backwards")
)

func New() (*Snowflake, error) {
	if config.Cfg.MachineID < 0 || config.Cfg.MachineID > maxMachineId {
		return nil, ErrInvalidMachineId
	}

	return &Snowflake{
		lastTimestamp: -1,
		machineId:     config.Cfg.MachineID,
		sequence:      0,
	}, nil
}

func (s *Snowflake) NextId() (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	timestamp := time.Now().UnixMilli()
	if timestamp < s.lastTimestamp {
		return 0, ErrorClockMovedBackwards
	}

	if timestamp == s.lastTimestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for timestamp <= s.lastTimestamp {
				timestamp = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}
	s.lastTimestamp = timestamp
	return (timestamp << timestampShift) | (s.machineId << machineIdShift) | s.sequence, nil
}

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const Base62Length = 62

func (s *Snowflake) NextBase62Id() (string, error) {
	id, err := s.NextId()
	if err != nil {
		return "", err
	}

	var buf []byte

	num := id

	for num > 0 {
		index := num % Base62Length
		buf = append(buf, base62Chars[index])
		num = num / Base62Length
	}

	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf), nil
}
