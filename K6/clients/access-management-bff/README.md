# Access Management BFF

The clients here cover the Access Management BFF API, the API the Access
Management frontend talks to. It is served by the same host as the frontend, so
the base URL a client is constructed with is the host serving that frontend in
the environment, not the platform host.

Generated from the `Altinn.AMUI` swagger document, one client
folder per swagger tag. No environment publishes that document, and the weekly
swagger check does not cover it, so a copy is kept by hand in
[`helpers/detect-new-swagger-versions/.swagger/altinn-access-management-frontend-bff.json`](../../../helpers/detect-new-swagger-versions/.swagger/altinn-access-management-frontend-bff.json).
The [helper README](../../../helpers/detect-new-swagger-versions/README.md#access-management-bff)
says how to check it for changes. The models are shared between the clients and live in
`common/common.types.js`, since most of them are used by more than one of them.
The three `Home` endpoints that serve the frontend itself are not covered, as
they return HTML and not JSON.

A few actions, such as changing the reportee or the selected language, answer
200 with an empty body, and most endpoints that remove something answer 204 No
Content. Their building blocks return a boolean that says whether the call
succeeded. The searches and a few lists answer 204 when they find nothing; their
building blocks then return an empty result.
