package main

import (
	"net/url"
	"strings"
)

const trainingPhone = "919824144698"
const trainingMessage = "Hello Intersoft, I am using Universal Flash ID and would like details about your professional data recovery training courses."

// Fixed destination and message. Never include disk data, logs or selected controller.
func trainingWhatsAppURL() string {
	return "https://wa.me/" + trainingPhone + "?text=" + url.QueryEscape(trainingMessage)
}

func trainingHint(family string) string {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "smi", "phison", "maxio", "jmicron", "marvell", "realtek", "yeestor", "silicongo", "jm", "rtl", "sg":
		return "Practical SSD / NVMe firmware recovery training. Enquire for details."
	default:
		return "HDD, SSD & NVMe recovery | MRT, PC-3000 | Practical lab training"
	}
}
