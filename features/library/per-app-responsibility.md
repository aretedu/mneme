# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | usage bar, file list, previews, deletion with confirmation | upload files directly to drive |
| drive | quotas, file rows, S3, owner callbacks, serving content | interpret file contents |
| cards, audio | create files through `drive/client`, release references when asked | talk to S3 |
| kit `objectstore` | S3 protocol details | know about quotas |
| infra | RustFS, bucket credentials | — |
