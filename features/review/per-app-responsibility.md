# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | session flow, keyboard grades, sends `X-Timezone`, charts | schedule cards |
| cards `review` | queue, schedulers, retiring, settings, log, statistics | read the cards table directly (uses the bridge) |
| cards `cards` | card list for the queue; deleting cards forgets their states | — |
