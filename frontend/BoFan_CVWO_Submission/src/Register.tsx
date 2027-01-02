import { useNavigate } from "react-router"
import { postJSON, UserAuthStateKey } from "./server.ts"
import type { userData } from "./models.ts"
import { isJSONErr, isUserData } from "./models.ts"

export default function Register() {

    let navigate = useNavigate()

    async function submitUser(event: React.SubmitEvent<HTMLFormElement>) {
        event.preventDefault()

        var username = document.getElementById("username") as HTMLInputElement
        var password = document.getElementById("password") as HTMLInputElement
        var errorDiv = document.getElementById("errorOut")
        if (username === null || password === null || errorDiv === null){
            console.error("Content not avaliable")
        }

        var formData: userData = {
            "username": username.value,
            "password": password.value,
            "time_reg": (new Date()).toISOString(),
            "is_admin": false
        }
        
        // Handle Errors
        var userResponse = await postJSON("register", formData)
        if (userResponse instanceof Error) {
            if (errorDiv != null){
                errorDiv.innerText = String(userResponse)
            }
            console.error(userResponse)
            return
        }
        
        if (isJSONErr(userResponse)) {
            if (userResponse.statuscode === 409){
                if (errorDiv != null){
                    errorDiv.innerText = "Password or username invalid"
                }
            } else {
                if (errorDiv != null) {
                    errorDiv.innerText = userResponse.status
                }
            }
        }

        // Valid registration
        if (isUserData(userResponse)) {
            localStorage.setItem(UserAuthStateKey, userResponse.username)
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
    </form>
}