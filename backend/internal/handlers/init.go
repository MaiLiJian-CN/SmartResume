package handlers

import "smartresume-backend/config"

var cfg *config.Config

func Init(c *config.Config) {
    cfg = c
}
