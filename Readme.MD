Router -> Site
 Sends and receives RouterMsg
 Routes IP packets


Site -> Localnet(tap,tun), Transport 

Transport -> ConnMgr, TcpMgmt (client, listener), UdpMgmt (client, listener)
ConnMgr -> ipconn

LocalNet -> Tap, Tun

ROUTER (IP Router Table) 
    maintains IP route table for SITE and TRANS
    SITE feeds a fixed IP range
    TRANS sends IP  ranges from the remote side


(NAT) Will add to Site later

TRANS - Tracks packet tracking, delivery, loss, CONN latency, duplication
    Can initiate multiple CONNs

CONN - maintains one or more connections

NET( CLIENT/SERVER )

LOCAL (TAP/TUN)


Messages

IP4
IP6
RouteAdv (Add Del)
SiteConfig (Add Del)