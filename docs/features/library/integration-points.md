# Integration points

| with | how |
| --- | --- |
| cards | photos via `internal/drive/client`; `cards.Group.ReleaseFiles` (through `fileOwners`) clears `card_images` |
| registry | `CopyFile` when a deck is copied |
| auth | `drive.Group.DeleteUserData` deletes all files of a deleted user |
| deck-document | imported links and library ids become new files |
