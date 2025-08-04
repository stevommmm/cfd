# CFD

Cloudflare dns updater

```bash
cfd -token xxxxx -zone example.com -record meow.example.com
```

Systemd setup

```
# cfd.timer
[Unit]
Description=Cloudflare DNS updater

[Timer]
OnBootSec=15min
OnUnitActiveSec=1d
RandomizedDelaySec=120

[Install]
WantedBy=timers.target
```
```
# cfd.service
[Unit]
Description=Cloudflare DNS updater

[Service]
Type=oneshot
ExecStart=/usr/local/bin/cfd -token xxxxx -zone example.com -record meow.example.com

[Install]
WantedBy=multi-user.target
```
