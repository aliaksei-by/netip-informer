package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	MQTT "github.com/eclipse/paho.mqtt.golang"
)

const MQTT_TOPIC = "/user/china/home-wx/dsw1"

var (
	wg          sync.WaitGroup
	rateUSD     float64
	rateEUR     float64
	rateRUB     float64
	temperature string
)

// курсы валют национального банка Республики Беларусь
func getRates() {
	defer wg.Done()

	url := "https://api.nbrb.by/exrates/rates/?periodicity=0"
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}

	var currencies []Currency
	err = json.Unmarshal(body, &currencies)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for _, rate := range currencies {
		if rate.CurAbbreviation == "USD" {
			rateUSD = rate.OfficialRate
		}

		if rate.CurAbbreviation == "EUR" {
			rateEUR = rate.OfficialRate
		}

		if rate.CurAbbreviation == "RUB" {
			rateRUB = rate.OfficialRate
		}
	}
}

var handlerMQTT MQTT.MessageHandler = func(client MQTT.Client, msg MQTT.Message) {
	defer wg.Done()

	if msg.Topic() == MQTT_TOPIC {
		temperature = string(msg.Payload())
	}
}

func main() {
	wg.Add(2)

	go getRates()

	opts := MQTT.NewClientOptions().AddBroker("tcp://mqtt.by:1883").SetUsername("china").SetPassword("password")
	opts.SetClientID("informer-go")
	opts.SetDefaultPublishHandler(handlerMQTT)

	opts.OnConnect = func(c MQTT.Client) {
		if token := c.Subscribe(MQTT_TOPIC, 0, handlerMQTT); token.Wait() && token.Error() != nil {
			panic(token.Error())
		}
	}

	client := MQTT.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	wg.Wait()

	c := Client{}

	err := c.Dial("tcp://192.168.1.100:34567")
	if err != nil {
		println("Dial", err.Error())
		return
	}

	titles, err := c.GetChannelsTitle()
	if err != nil {
		println("GetChannelTitle", err.Error())
		return
	}

	fmt.Printf("titles=%v\n", titles)

	sign := ""
	if len(temperature) > 0 && temperature[0] != '-' {
		sign = "+"
	}

	titles[0] = fmt.Sprintf("%s%s*C  USD:%.2f  EUR:%.2f  RUB:%.2f", sign, temperature, rateUSD, rateEUR, rateRUB)

	err = c.SetChannelsTitle(titles) // возвращает ошибку, но на самом деле названия каналов меняются
	if err != nil {
		println("SetChannelsTitle", err.Error())
		return
	}
}
