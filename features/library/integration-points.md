# Integration points

| with | how |
| --- | --- |
| cards | photos via `drive/client`; `FileOwnerService.ReleaseFiles` clears `card_images` |
| audio | clips, bundles and lessons via `drive/client`; release callback |
| registry | `CopyFile` when a deck or character is copied |
| auth | `UserDataService/DeleteUserData` deletes all files of a deleted user |
| deck-document | imported links and library ids become new files |
