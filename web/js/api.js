const API_BASE = "/api";

// apiFetch wraps fetch with credentials and JSON headers, throws on non-ok responses.
export async function apiFetch(path, options = {}) {
    const res = await fetch(API_BASE + path, {
        credentials: "include",
        headers: {
            "Content-Type": "application/json",
            ...options.headers
        },
        ...options
    });

    if (!res.ok) {
        const text = await res.text();
        throw new Error(text);
    }

    if (res.status === 204) return null;
    return res.json();
}

/* Auth */
export const getMe = () => apiFetch("/me");
export const login = (identifier, password) =>
    apiFetch("/login", {
        method: "POST",
        body: JSON.stringify({ identifier, password })
    });

export const register = (username, email, password, firstName, lastName, age, gender) =>
    apiFetch("/register", {
        method: "POST",
        body: JSON.stringify({ username, email, password, firstName, lastName, age, gender })
    });

export const logout = () =>
    apiFetch("/logout", { method: "POST" });

/* Posts */
export const getPosts = () => apiFetch("/posts");
export const createPost = (title, content, categories) =>
    apiFetch("/posts", {
        method: "POST",
        body: JSON.stringify({ title, content, categories })
    });

/* Categories */
export const getCategories = () => apiFetch("/categories");

/* Comments */
export const getComments = (postID) =>
    apiFetch(`/comments?post_id=${postID}`);

export const createComment = (postID, content) =>
    apiFetch("/comments", {
        method: "POST",
        body: JSON.stringify({ post_id: parseInt(postID), content })
    });

/* Reactions */
export const react = (targetType, targetID, value) =>
    apiFetch("/reactions", {
        method: "POST",
        body: JSON.stringify({
            target_type: targetType,
            target_id: parseInt(targetID),
            value
        })
    }
);

/* Users */
export const getUsers = () => apiFetch("/users");

/* Messages */
export const getMessages = (userId, offset = 0) =>
    apiFetch(`/messages?with=${userId}&offset=${offset}`);

export const getConversationSummaries = () =>
    apiFetch("/messages/conversations");

export const markConversationAsRead = (userId) =>
    apiFetch(`/messages/read?with=${userId}`, { method: "POST" });
