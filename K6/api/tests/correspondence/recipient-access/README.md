# Who can read a correspondence

These tests send a correspondence with an attachment to an organisation on
`bruno-correspondence`, and check who can read it through Dialogporten and
Correspondence. The resource's policy grants read on the access package
`ordinaer-post-til-virksomheten`, with authentication level 4 for persons and
level 3 for system users.

- `system-user-reads-correspondence.js`: a system user with the access package
  finds the dialog and downloads the attachment through the dialog's link.
- `system-user-without-access-package.js`: a system user with another access
  package does not find the dialog, and is refused the dialog and the
  attachment.
- `person-at-level-3.js`: the daglig leder, logged in at level 3, is refused the
  dialog and the attachment.

The organisations are the customers in
`authentication/change-request-system-user/end-users-<env>.csv`. The system
user tests register a system, have the customer approve a system user on it,
and remove both again in the teardown. The system user token comes from the
token generator's `GetSystemUserToken`, which issues level 3 like Maskinporten.

The setup waits until the sender sees the correspondence published with a
dialog. The dialog turns up before the correspondence is published, and until
then Correspondence answers the recipient with 404. The correspondences are not
removed afterwards, like in the other correspondence tests.

Runs in at23, where the tests were verified.
