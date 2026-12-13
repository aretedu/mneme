# Business context

- The owner runs mneme alone and needs to answer «what happened to this person?» without SQL:
  support questions, abuse, failed payments, AI cost per user.
- «Tokens» means both: agent access tokens (OAuth and personal) and AI model tokens with their cost.
- Every admin action names a reason and is journaled, so a later look shows who did what and why.
- Escalation is impossible from the web: the role is granted only in the users container.
- Admin views are journaled too: looking at someone's data is itself recorded.
- User data and events disappear with the account; the admin journal stays, with the name as it
  was, because it is a record of admin work.
