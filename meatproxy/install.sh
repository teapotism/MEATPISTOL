#!/bin/bash

sudo cp meatproxy.service /etc/systemd/system
sudo chmod 0664 /etc/systemd/system/meatproxy.service
sudo systemctl daemon-reload
sudo systemctl enable meatproxy.service
sudo systemctl start meatproxy.service
