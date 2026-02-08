package main

import (
	"flag"
	"log/slog"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	server := flag.String("server", "mqtt://localhost:1883", "MQTT server URL")
	username := flag.String("username", "", "MQTT username")
	password := flag.String("password", "", "MQTT password")
	isTls := flag.Bool("tls", false, "Use TLS for MQTT connection")

	interval := flag.Duration("interval", 60*time.Second, "Interval between poll")

	deviceID := flag.Int("deviceid", 10, "Device ID to use in MQTT topic")
	serialPort := flag.String("port", "/dev/ttyUSB0", "Port série Modbus")
	biMaster := flag.Bool("bimaster", false, "Enable bi-master mode")

	debug := flag.Bool("debug", false, "Active le logging de debug")

	flag.Parse()

	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if *debug {
		opts.Level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))

	logger.Info("Démarrage de la passerelle iSystem",
		"port", *serialPort,
		"interval", *interval,
		"deviceid", *deviceID)

	// --- MQTT Client ---
	writeTopics := make([]string, 0, len(WriteTable))
	for topic := range WriteTable {
		writeTopics = append(writeTopics, topic)
	}

	mqttClient, err := NewMQTTClient(*server, *username, *password, *isTls, logger, writeTopics)
	if err != nil {
		logger.Error("Erreur lors de la création du client MQTT", "error", err)
		return
	}

	if err := mqttClient.Connect(); err != nil {
		logger.Error("Erreur lors de la connexion au serveur MQTT", "error", err)
		return
	}

	// --- Modbus Client ---
	modbusClient := NewISystemModbusClient(*serialPort, *deviceID, *biMaster, logger)

	// --- Main Loop ---
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for {
		// Publish watchdog
		mqttClient.Publish("reading", "ON", true)

		// Wait for our turn if in bi-master mode
		modbusClient.WaitTimeSlot()

		startTime := time.Now()
		for _, zone := range ZoneTable {
			readZone(modbusClient, mqttClient, ReadTable, zone, logger)
		}
		duration := time.Since(startTime)
		logger.Debug("Les lectures Modbus ont pris", "duration", duration)
		if duration > maxReadDuration && *biMaster {
			logger.Warn("Les lectures Modbus prennent trop de temps, des lectures pourraient être ignorées.")
		}

		// Process write queue
	writeLoop:
		for {
			select {
			case msg := <-mqttClient.writeQueue:
				modbusClient.WaitTimeSlot()
				writeMessage(modbusClient, WriteTable, msg, logger, mqttClient.baseTopic)
			default:
				break writeLoop
			}
		}

		logger.Info("Attente du prochain cycle de lecture...")
		<-ticker.C
	}
}

func readZone(modbusClient *ISystemModbusClient, mqttClient *MQTTClient, readTable map[uint16]interface{}, zone Zone, logger *slog.Logger) {
	logger.Debug("Lecture de la zone", "address", zone.Address, "quantity", zone.Quantity)
	rawData, err := modbusClient.ReadRegisters(zone.Address, zone.Quantity)
	if err != nil {
		logger.Error("Erreur lors de la lecture Modbus", "address", zone.Address, "error", err)
		return
	}

	for i := 0; i < int(zone.Quantity); {
		address := zone.Address + uint16(i)
		if def, ok := readTable[address]; ok {
			var neededValues int
			switch d := def.(type) {
			case *TagDefinition:
				neededValues = d.NeededValues
				if i+neededValues > len(rawData) {
					logger.Warn("Pas assez de données pour le tag", "tag", d.TagName)
					i++
					continue
				}
				value := d.Convert(rawData[i : i+neededValues])
				if value != nil && value != d.lastValue {
					logger.Debug("Publication", "topic", d.TagName, "value", value)
					mqttClient.Publish(d.TagName, value, true)
					d.lastValue = value
				}
			case *MultipleTagDefinition:
				neededValues = d.NeededValues
				if i+neededValues > len(rawData) {
					logger.Warn("Pas assez de données pour le tag multiple", "address", address)
					i++
					continue
				}
				if d.lastValues == nil {
					d.lastValues = make([]interface{}, len(d.Definitions))
				}
				for idx, subDef := range d.Definitions {
					value := subDef.Convert(rawData[i : i+neededValues])
					if value != nil && value != d.lastValues[idx] {
						logger.Debug("Publication", "topic", subDef.TagName, "value", value)
						mqttClient.Publish(subDef.TagName, value, true)
						d.lastValues[idx] = value
					}
				}
			}
			if neededValues > 1 {
				i += neededValues
			} else {
				i++
			}
		} else {
			i++
		}
	}
}

func writeMessage(modbusClient *ISystemModbusClient, writeTable map[string]*WriteTagDefinition, msg mqtt.Message, logger *slog.Logger, baseTopic string) {
	topic := strings.TrimPrefix(msg.Topic(), baseTopic)
	payload := string(msg.Payload())
	logger.Debug("Traitement du message d'écriture", "topic", topic, "payload", payload)

	if def, ok := writeTable[topic]; ok {
		values := def.Convert(payload)
		if values != nil {
			err := modbusClient.WriteRegisters(def.Address, values)
			if err != nil {
				logger.Error("Erreur lors de l'écriture Modbus", "address", def.Address, "error", err)
			} else {
				logger.Info("Valeur écrite sur Modbus", "address", def.Address, "values", values)
			}
		}
	}
}
