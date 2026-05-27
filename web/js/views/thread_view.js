import { navigate } from "../router.js";
import {
    getPosts,
    getComments,
    createComment,
    react,
    getMe
} from "../api.js";

/*
threadView renders a single post thread:
the post content, like/dislike buttons, comment list, and comment form.
*/
export async function threadView() {
    const app = document.getElementById("app");

    const params = new URLSearchParams(window.location.search);
    const postID = params.get("id");

    if (!postID) {
        app.innerHTML = "<h2>Post not found</h2>";
        return;
    }

    app.innerHTML = `<p>Loading thread...</p>`;

    const posts = await getPosts();
    const post = posts.find(p => p.id == postID);

    if (!post) {
        app.innerHTML = "<h2>Post not found</h2>";
        return;
    }

    const comments = await getComments(postID);

    let user = null;
    try {
        user = await getMe();
    } catch (_) {}

    app.innerHTML = `
        <button id="backHome">← Back</button>

        <h2>${post.title}</h2>

        <div class="thread-post">
            <p>${post.content}</p>

            <div>
                <button id="likePost">👍</button>
                <button id="dislikePost">👎</button>
                <span>${post.likes} 👍 | ${post.dislikes} 👎</span>
            </div>
        </div>

        <h3>Comments</h3>
        <div id="commentsContainer"></div>

        ${user ? `
            <h3>Add a comment</h3>
            <textarea id="newComment"></textarea>
            <button id="sendComment">Send</button>
        ` : `<p>Login to comment.</p>`}
    `;

    document.getElementById("backHome")
        .addEventListener("click", () => navigate("/"));

    document.getElementById("likePost")
        .addEventListener("click", async () => {
            await react("posts", postID, 1);
            navigate("/thread?id=" + postID);
        });

    document.getElementById("dislikePost")
        .addEventListener("click", async () => {
            await react("posts", postID, -1);
            navigate("/thread?id=" + postID);
        });

    const container = document.getElementById("commentsContainer");

    if (!comments || comments.length === 0) {
        container.innerHTML = "<p>No comments yet.</p>";
    } else {
        container.innerHTML = comments.map(c => `
            <div class="comment">
                <p>${c.content}</p>
                <div>
                    <button data-id="${c.id}" class="likeComment">👍</button>
                    <button data-id="${c.id}" class="dislikeComment">👎</button>
                    <span>${c.likes} 👍 | ${c.dislikes} 👎</span>
                </div>
            </div>
        `).join("");
    }

    // Attach like/dislike listeners to each comment
    document.querySelectorAll(".likeComment")
        .forEach(btn => {
            btn.addEventListener("click", async () => {
                await react("comments", btn.dataset.id, 1);
                navigate("/thread?id=" + postID);
            });
        });

    document.querySelectorAll(".dislikeComment")
        .forEach(btn => {
            btn.addEventListener("click", async () => {
                await react("comments", btn.dataset.id, -1);
                navigate("/thread?id=" + postID);
            });
        });

    if (user) {
        document.getElementById("sendComment")
            .addEventListener("click", async () => {
                const content =
                    document.getElementById("newComment").value.trim();

                if (!content) return;

                await createComment(postID, content);
                navigate("/thread?id=" + postID);
            });
    }
}
