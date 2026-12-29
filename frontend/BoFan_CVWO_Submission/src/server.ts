const LOCALHOST = "http://localhost:8080/"

export type postData = null | {
    [key: string]: string | string[];
}

export function isStringArr(value: unknown): value is string[] {
    return Array.isArray(value) && value.every((element) => {return typeof element === "string"})
}

export async function getJSON(path:string): Promise<postData> {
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