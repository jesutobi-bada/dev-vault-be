# Frontend OAuth Integration Guide

This guide explains how to integrate your frontend application with the Dev-Vault backend authentication system.

## Overview

The backend uses a standard OAuth 2.0 flow for GitHub and Google. The logic is handled entirely by the backend to keep credentials secure.

---

## 1. Initiation

To start the login process, redirect the user's browser (or a popup) to the following endpoint:

**Endpoint:** `GET /api/v1/auth/login/:provider`
- `:provider` can be `github` or `google`.

**Example:**
```html
<!-- Simple Link -->
<a href="http://localhost:8080/api/v1/auth/login/github">Login with GitHub</a>
```

**What happens:**
1. The user clicks the link.
2. The backend generates a provider-specific authorization URL.
3. The backend responds with a `307 Temporary Redirect` to the provider (GitHub/Google).

---

## 2. User Consent

The user will see the standard GitHub/Google authorization screen. Once they approve:
1. The provider redirects the user back to the backend callback URL.
2. The URL looks like: `http://localhost:8080/api/v1/auth/callback/:provider?code=...`

---

## 3. Handling the Result

Currently, the backend processes the token exchange and user synchronization and returns the user data as **JSON**.

**Response Format:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "id": "uuid-string",
    "email": "user@example.com",
    "firstName": "John",
    "lastName": "Doe",
    "avatarUrl": "https://...",
    "createdAt": "2024-03-10T..."
  }
}
```

### Recommendation for Single Page Apps (SPA)
Because the final step ends with the backend sending JSON to the browser, you should handle this in one of two ways:

1. **Popup Window**: Open the login in a small popup. Listen for the `message` event or poll the popup's URL to extract the data when it finishes.
2. **State Management**: In a future update, we will likely add a redirect back to a frontend URL (e.g., `http://localhost:3000/auth-success?token=...`) so you can save the session in LocalStorage or a Cookie.

---

## 4. Using the API Key

After logging in, users will typically generate or retrieve an **API Key**. For all protected routes (anything under `/api/v1/` except health and auth), you must include the key in the headers:

**Header:** `Authorization: ApiKey <your-api-key>`

**Example with Fetch:**
```javascript
fetch('http://localhost:8080/api/v1/links', {
  headers: {
    'Authorization': 'ApiKey my-secret-vault-key-123'
  }
})
```

---

## Troubleshooting
- **CORS Errors**: The backend is currently configured to allow all origins (`*`) in development.
- **Provider Not Supported**: If you send an invalid provider name, you will receive a `400 Bad Request`.
