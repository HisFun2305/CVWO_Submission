import type { jsonData } from "./types";
import { reRenderHeaderHook } from "./Header";

const LOCALHOST = "http://localhost:8080/"
const IsAuthHeader = "Is-Auth"
const ErrorHeader = "Error-Out"
export const UserAuthStateKey = "currentUser"

export async function getJSON(path: string): Promise<jsonData> { // TO-DO: check authentication status; update header accordingly
    const url = new URL(LOCALHOST+path)
    const options: RequestInit = {
        method: "GET",
        credentials: "include"
    }
    try {
        const response = await fetch(url, options)
        const jsonData = await response.json()
        setUserAuth(response.headers.get(IsAuthHeader))
        const errString = response.headers.get(ErrorHeader)
        if (errString) {
            console.error(errString)
        }
        return jsonData
    } catch (error) {
        
        console.error(error)
        return null
    }
}

export async function postJSON(path : string, data: jsonData): Promise<jsonData | Error>
 {
    const url = new URL(LOCALHOST + path)
    const payload: RequestInit = {
        method: "POST",
        credentials: "include",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify(data)
    }
    try {
        const response = await fetch(url, payload)
        const jsonData = await response.json()
        return jsonData
    } catch (error){
        return new Error(String(error))
    }
}

export function setUserAuth(isAuth: string | null) {
    if (isAuth !== "true") {
        localStorage.setItem(UserAuthStateKey, "")
        reRenderHeaderHook("")
    }
}