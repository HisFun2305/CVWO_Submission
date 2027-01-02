export type userData = {
    userid?: string;
    username: string;
    time_reg?: string;
    password?: string;
    is_admin: boolean
}

export function isUserData(value: unknown): value is userData { // TO-DO: Better type guard
    if (value instanceof Object) {
        return value.hasOwnProperty("username") && value.hasOwnProperty("time_reg") && value.hasOwnProperty("is_admin")
    }
    return false
}

export type postData = {
    title : string,
    author : string,
    body : string
}

export type jsonData = null | {
    [key: string]: any;
}

export function isStringArr(value: unknown): value is string[] {
    return Array.isArray(value) && value.every((element) => {return typeof element === "string"})
}

export type jsonErr = {
    statuscode : number,
    status : string
    code? : number
    error? : string
}

export function isJSONErr(value: unknown): value is jsonErr {
    if (value instanceof Object){
        return value.hasOwnProperty("statuscode") && value.hasOwnProperty("status")
    }
    return true
}