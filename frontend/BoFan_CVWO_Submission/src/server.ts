const LOCALHOST = "http://localhost:8080/"

export type postData = null | {
    [key: string]: any;
}

export function isStringArr(value: unknown): value is string[] {
    return Array.isArray(value) && value.every((element) => {return typeof element === "string"})
}

export async function getJSON(path: string): Promise<postData> {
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

export async function postJSON(path : string, data: postData): Promise<postData | Error>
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