# Accounts and recovery

- **A forgotten password is reset by email through Synapse's own password reset.** "Forgot password?" on the login page asks for the account's email; Synapse emails a link, and once it's opened the new password is set and you're signed in. Reason not recorded. Rejected: the Go server sending its own recovery emails with Hyggr's `recovery` table. *2026-12-02, issue #129.*
- **Resetting the password keeps the account's other devices signed in.** Reason not recorded. Rejected: signing them all out (Synapse's default). *2026-12-02, issue #129.*
- **Resetting the password leaves the encryption keys alone.** The new sign-in has to be verified from another device to read earlier encrypted messages. Reason not recorded. Rejected: making new encryption keys and a new key backup, as the guest upgrade does. *2026-12-02, issue #129.*
- **You can sign in with the email on your account instead of the username.** Reason not recorded. Rejected: recovering only the password. *2026-12-02, issue #129.*
