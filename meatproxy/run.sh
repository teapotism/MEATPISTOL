#!/bin/bash -x

# Copyright 2017, The Meatpistol Open Source Project
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# fetch ip / instance info
IP=$(dig +short myip.opendns.com @resolver1.opendns.com)
INSTANCE_ID=$(ec2metadata --instance-id)
PROXY_KEY="proxy"
SPORT_KEY="src_port"
DPORT_KEY="dst_port"
REGION="us-west-1"

# fetch instance tags
PROXY=$(aws ec2 describe-tags --filters "Name=resource-id,Values=$INSTANCE_ID" "Name=key,Values=$PROXY_KEY" --region=$REGION --output=text | cut -f5)
SPORT=$(aws ec2 describe-tags --filters "Name=resource-id,Values=$INSTANCE_ID" "Name=key,Values=$SPORT_KEY" --region=$REGION --output=text | cut -f5)
DPORT=$(aws ec2 describe-tags --filters "Name=resource-id,Values=$INSTANCE_ID" "Name=key,Values=$DPORT_KEY" --region=$REGION --output=text | cut -f5)
echo << EOF >> proxy.config
PROXY=$PROXY
SPORT=$SPORT
DPORT=$DPORT
EOF

# nuke iptables rules
iptables -P INPUT ACCEPT
iptables -P FORWARD ACCEPT
iptables -P OUTPUT ACCEPT
iptables -t nat -F
iptables -t mangle -F
iptables -F
iptables -X

# ensure ip forwarding is enabled, add proxy rules
sysctl -w net.ipv4.ip_forward=1
iptables -t nat -i eth0 -A PREROUTING -p tcp --dport $SPORT -j DNAT \
    --to-destination $PROXY:$DPORT
iptables -A INPUT -p tcp --dport $SPORT -j ACCEPT
iptables -t nat -A POSTROUTING -p tcp --dport $DPORT -j MASQUERADE

# cycle iptables and print new rules
iptables -L -t nat -v
