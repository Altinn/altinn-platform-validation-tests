// Copies text to the clipboard, and says so in a toast at the bottom of the
// page.

const toast = document.getElementById("toast");
let hideTimer = 0;

/**
 * Copies the text, and shows that it did, or why it could not.
 *
 * @param {string} text The text to copy.
 * @param {string} what What was copied, for the toast, e.g. "the column partyId".
 */
export async function copyText(text, what) {
    try {
        await navigator.clipboard.writeText(text);
        showToast(`Copied ${what}`);
    } catch (err) {
        showToast(`Could not copy: ${err.message}`);
    }
}

/**
 * Shows a short message at the bottom of the page for a moment.
 *
 * @param {string} message The message.
 */
function showToast(message) {
    // An open dialog covers the page, so the toast goes in it.
    (document.querySelector("dialog[open]") ?? document.body).append(toast);
    toast.textContent = message;
    toast.hidden = false;
    clearTimeout(hideTimer);
    hideTimer = setTimeout(() => toast.hidden = true, 1800);
}
