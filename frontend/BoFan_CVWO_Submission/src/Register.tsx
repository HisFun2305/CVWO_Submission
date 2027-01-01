import { useNavigate } from "react-router"
import { postJSON } from "./server.ts"

type userData = {
    username: string;
    time_reg: string;
    password?: string
}

function isUserData(value: unknown): value is userData {
    if (value != null && value instanceof Object) {
        return value.hasOwnProperty("username") && value.hasOwnProperty("time_reg")
    }
    return false
}

export default function Register() {

    let navigate = useNavigate()
    
    async function submitUser(event: React.SubmitEvent<HTMLFormElement>) {
        event.preventDefault()

        var username = document.getElementById("username") as HTMLInputElement
        var password = document.getElementById("password") as HTMLInputElement
        var errorDiv = document.getElementById("errorOut")

        var formData: userData = {
            "username": username.value,
            "password": password.value,
            "time_reg": (new Date()).toISOString()
        }
        
        var userResponse = await postJSON("register", formData)
        if (userResponse instanceof Error) {
            if (errorDiv != null){
                errorDiv.innerText = String(userResponse)
            }
            console.error(userResponse)
            return
        }
        console.log(userResponse)
        if (isUserData(userResponse)) {
            localStorage.setItem("currentUser", userResponse.username) // TO-DO: pull out into an auth function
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