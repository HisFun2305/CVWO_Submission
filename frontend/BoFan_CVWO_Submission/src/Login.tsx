import { useNavigate } from "react-router"
import { postJSON, UserAuthStateKey } from "./server.ts"
import type { userData } from "./models.ts"
import { isJSONErr, isUserData } from "./models.ts"

export default function Login() {

    let navigate = useNavigate()

    async function submitUser(event: React.SubmitEvent<HTMLFormElement>) {
        event.preventDefault()

        var username = document.getElementById("username") as HTMLInputElement
        var password = document.getElementById("password") as HTMLInputElement
        var errorDiv = document.getElementById("errorOut")

        var formData: userData = {
            "username": username.value,
            "password": password.value,
            "is_admin": false
        }
        
        var userResponse = await postJSON("login", formData)

        // Handle errors
        if (userResponse instanceof Error) {
            if (errorDiv != null){
                errorDiv.innerText = String(userResponse)
            }
            console.error(userResponse)
            return
        }

        if (isJSONErr(userResponse)) {
            if (userResponse.statuscode === 401){
                if (errorDiv != null){
                    errorDiv.innerText = "Password or username invalid"
                }
            } else {
                if (errorDiv != null) {
                    errorDiv.innerText = userResponse.status
                }
            }
        }

        // Valid Login
        if (isUserData(userResponse)) {
            localStorage.setItem(UserAuthStateKey, userResponse.username) // TO-DO: need to set admin status also
            navigate("/")
        }
    }


    return <form onSubmit={submitUser}>
        <label htmlFor="username">Username</label>
        <input id="username"></input>
        <label htmlFor="password">Password</label>
        <input id="password"></input>
        <button type="submit">submit</button>
        <div id="errorOut"></div>
    </form> // TODO: add a redirect button to /register
}