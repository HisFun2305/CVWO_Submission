import type { SyntheticEvent } from "react";
import { useLocation, Link } from "react-router";
import { postJSON } from "./server";

export default function PostForm() {
    return <><form onSubmit={postFormData}>
        <input type="text" id="title" />
        <input type="text" id="author" />
        <input type="text" id="body" />
        <button type="submit">submit</button>
    </form>
    < CancelButton />
    </>
}

async function postFormData(event: SyntheticEvent) {
    event.preventDefault()
    var titleInput = document.getElementById("title") as HTMLInputElement
    var authorInput = document.getElementById("author") as HTMLInputElement
    var bodyInput = document.getElementById("body") as HTMLInputElement

    if (titleInput === null || authorInput === null || bodyInput === null){
        console.error("Content not avaliable")
        return
    }

    var formData = {
        "title" : titleInput.value,
        "author" : authorInput.value,
        "body" : bodyInput.value
    }

    var response = await postJSON("post_form", formData)
    console.log(response)
}

function CancelButton() {
    const location = useLocation()
    var original = ""
    if (location.state === null || location.state.parent === null || typeof location.state.parent !== "string" ) {
        original = "/"
    } else {
    original = location.state.parent}
    return <Link to={original}><button>Cancel</button></Link>
}