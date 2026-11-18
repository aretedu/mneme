# Integration points

| with | how |
| --- | --- |
| cards | gRPC `DeckContentService.ListDeckCards` (spoken text and voice per side) |
| library | `drive/client` store and delete; drive calls `ReleaseFiles` when a user deletes audio |
| cards-and-plugins | the `voice` plugin chooses a voice or character and text per side |
| registry | character publishing and copies |
| auth | `UserDataService/DeleteUserData` on account deletion |
