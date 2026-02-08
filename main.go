package main

import (
	"flag"
	"log/slog"
	"os"
	"time"
)

func main() {
	server := flag.String("server", "mqtt://localhost:1883", "MQTT server URL")
	username := flag.String("username", "", "MQTT username")
	password := flag.String("password", "", "MQTT password")
	isTls := flag.Bool("tls", false, "Use TLS for MQTT connection")

	interval := flag.Duration("interval", 60*time.Second, "Interval between poll")

	deviceid := flag.Int("deviceid", 10, "Device ID to use in MQTT topic")
	serialPort := flag.String("port", "/dev/ttyUSB0", "Port série Modbus")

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
		"deviceid", *deviceid)

	mqttClient, err := NewMQTTClient(*server, *username, *password, *isTls, logger, []string{})
	if err != nil {
		logger.Error("Erreur lors de la création du client MQTT", "error", err)
		return
	}

	if err := mqttClient.Connect(); err != nil {
		logger.Error("Erreur lors de la connexion au serveur MQTT", "error", err)
		return
	}

}
