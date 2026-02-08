package main

import (
	"crypto/tls"
	"log/slog"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTTClient struct {
	client     mqtt.Client
	logger     *slog.Logger
	baseTopic  string
	writeQueue chan mqtt.Message
}

func NewMQTTClient(server, username, password string, isTls bool, logger *slog.Logger, subjects []string) (*MQTTClient, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(server)
	opts.SetUsername(username)
	opts.SetPassword(password)
	if isTls {
		opts.SetTLSConfig(&tls.Config{InsecureSkipVerify: false})
	}

	baseTopic := "heating/"
	opts.SetWill(baseTopic+"reading", "OFF", 1, true)

	c := &MQTTClient{
		logger:     logger.With("module", "mqtt"),
		baseTopic:  baseTopic,
		writeQueue: make(chan mqtt.Message, 10), // Buffered channel
	}

	subscriptions := make(map[string]byte)

	// Creation des sujets de souscription à partir de la liste fournie
	for _, valeur := range subjects {
		clef := baseTopic + valeur
		subscriptions[clef] = 2
	}

	opts.OnConnect = func(client mqtt.Client) {
		c.logger.Info("Connected to MQTT server", "server", server)
		if len(subscriptions) > 0 {
			client.SubscribeMultiple(subscriptions, c.handleIncomingMessage)
		}
		client.Publish(c.baseTopic+"reading", 1, true, "ON")
	}

	c.client = mqtt.NewClient(opts)

	return c, nil
}

func (m *MQTTClient) Connect() error {
	if token := m.client.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

func (m *MQTTClient) handleIncomingMessage(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := string(msg.Payload())

	m.logger.Info("Message reçu pour écriture", "topic", topic, "payload", payload)
	m.writeQueue <- msg
}

func (m *MQTTClient) Publish(topic string, payload interface{}, retain bool) {
	m.client.Publish(m.baseTopic+topic, 1, retain, payload)
}
