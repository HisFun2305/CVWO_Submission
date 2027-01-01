import type { jsonData } from "./types";

const LOCALHOST = "http://localhost:8080/"

export async function getJSON(path: string): Promise<jsonData> {
    const url = new URL(LOCALHOST+path)
    try {
        const response = await fetch(url)
        const jsonData = await response.json()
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