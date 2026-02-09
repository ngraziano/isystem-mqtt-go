package main

import (
	"log/slog"
	"time"

	"github.com/goburrow/modbus"
)

// ISystemModbusClient wraps the modbus client to handle iSystem specific logic.
type ISystemModbusClient struct {
	handler    *modbus.RTUClientHandler
	client     modbus.Client
	logger     *slog.Logger
	deviceID   byte
	serialPort string
}

// NewISystemModbusClient creates a new client for iSystem communication.
func NewISystemModbusClient(port string, deviceID int, logger *slog.Logger) *ISystemModbusClient {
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
		deviceID:   byte(deviceID),
		serialPort: port,
	}
}

// ReadRegisters reads registers from the modbus device.
func (c *ISystemModbusClient) ReadRegisters(address, quantity uint16) ([]uint16, error) {
	results, err := c.client.ReadHoldingRegisters(address, quantity)
	if err != nil {
		c.handler.Close()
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
	if err != nil {
		c.handler.Close()
	}
	return err
}
