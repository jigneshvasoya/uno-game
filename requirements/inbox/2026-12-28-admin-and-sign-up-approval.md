Asked in the project thread, 2026-12-28. The project owner's words, as written:

"1) for sign up, allow any one to sign up and let admin user accepted newly signed up user. 2) for now, it will be my computer. But in future it will be internet. if possible, you can add proxy with self-signed certificate for now.
Also, add new requirement: add admin-ui for administrator of this app like user management. feature control, etc. add built in feature flag using database on admin ui to control features. process this new requirement and execute flow."

Point 1 answers the question behind SEC-003 in the risk register: should new players need an invite code, or can anyone sign up? Point 2 is about SEC-004 (the HTTPS proxy) and is handled separately; it matters here only because the admin area must also be safe on the internet.
