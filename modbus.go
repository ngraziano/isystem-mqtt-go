package main

import (
	"log/slog"
	"time"

	"github.com/goburrow/modbus"
	"github.com/goburrow/serial"
)

const (
	// In bi-master mode, the peer is master for 5s, then we can be master for 5s.
	timeSlot        = 5 * time.Second
	waitingTimeout  = 400 * time.Millisecond
	maxReadDuration = timeSlot - waitingTimeout
)

// ISystemModbusClient wraps the modbus client to handle iSystem specific logic like bi-master mode.
type ISystemModbusClient struct {
	handler    *modbus.RTUClientHandler
	client     modbus.Client
	logger     *slog.Logger
	biMaster   bool
	deviceID   byte
	serialPort string
}

// NewISystemModbusClient creates a new client for iSystem communication.
func NewISystemModbusClient(port string, deviceID int, biMaster bool, logger *slog.Logger) *ISystemModbusClient {
	handler := modbus.NewRTUClientHandler(port)
	handler.BaudRate = 9600
	handler.DataBits = 8
	handler.Parity = "N"
	handler.StopBits = 1
	handler.SlaveId = byte(deviceID)
	handler.Timeout = 1 * time.Second

	return &ISystemModbusClient{
		handler:    handler,
		client:     modbus.NewClient(handler),
		logger:     logger.With("module", "modbus"),
		biMaster:   biMaster,
		deviceID:   byte(deviceID),
		serialPort: port,
	}
}

// WaitTimeSlot waits for the bus to be free in bi-master mode.
func (c *ISystemModbusClient) WaitTimeSlot() {
	if !c.biMaster {
		return
	}

	c.logger.Debug("Bi-master mode: waiting for peer to be master.")

	port, err := serial.Open(&serial.Config{
		Address:  c.serialPort,
		BaudRate: c.handler.BaudRate,
		DataBits: c.handler.DataBits,
		StopBits: c.handler.StopBits,
		Parity:   c.handler.Parity,
		Timeout:  waitingTimeout,
	})
	if err != nil {
		c.logger.Error("Failed to open serial port for WaitTimeSlot", "error", err)
		return
	}
	defer port.Close()

	// 2. Read until we see data from the peer
	buffer := make([]byte, 100)
	loops := 0
	maxLoops := int(timeSlot*3/waitingTimeout) + 1
	for loops < maxLoops {
		n, err := port.Read(buffer)
		if err != nil && err.Error() != "timeout" {
			c.logger.Error("Error while waiting for peer master", "error", err)
			return
		}
		if n > 0 {
			break // Data received, peer is master
		}
		loops++
	}

	if loops >= maxLoops {
		c.logger.Warn("Never received data from peer. Consider removing --bimaster flag.")
	}

	// 3. Wait for the peer to go silent
	c.logger.Debug("Bi-master mode: waiting for peer to be slave.")
	for {
		n, err := port.Read(buffer)
		if err != nil && err.Error() != "timeout" {
			c.logger.Error("Error while waiting for peer slave", "error", err)
			return
		}
		if n == 0 {
			break // No more data, we are now master
		}
	}

	c.logger.Debug("Bi-master mode: we are master now.")
}

// ReadRegisters reads registers from the modbus device.
func (c *ISystemModbusClient) ReadRegisters(address, quantity uint16) ([]uint16, error) {
	results, err := c.client.ReadHoldingRegisters(address, quantity)
	if err != nil {
		return nil, err
	}
	// The library returns a byte array, we need to convert it to a slice of uint16
	var values []uint16
	for i := 0; i < len(results); i += 2 {
		values = append(values, uint16(results[i])<<8|uint16(results[i+1]))
	}
	return values, nil
}

// WriteRegisters writes registers to the modbus device.
func (c *ISystemModbusClient) WriteRegisters(address uint16, values []uint16) error {
	// The library expects a byte array.
	var data []byte
	for _, v := range values {
		data = append(data, byte(v>>8), byte(v))
	}
	_, err := c.client.WriteMultipleRegisters(address, uint16(len(values)), data)
	return err
}
