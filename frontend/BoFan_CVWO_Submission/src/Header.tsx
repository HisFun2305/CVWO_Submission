import { useState } from "react";
import { useLocation, Link, Outlet } from "react-router";
import { getJSON, setUserAuth } from "./server";

/** Function to trigger a re-render of the ShowUser element in the header */
export var reRenderHeaderHook: React.Dispatch<React.SetStateAction<string | null>>

export default function Header(){
    var location = useLocation()
    return <>
        <Link to="/post_form" state={{ "parent": location.pathname }}>
            <button>Post!</button>
        </Link>
        < ShowUser />
        < Outlet />
    </>
}

export function ShowUser() { 
    var [currentUser, setCurrentUser] = useState(localStorage.getItem("currentUser"))
    reRenderHeaderHook = setCurrentUser
    if (currentUser === null || currentUser === "") {
        return <Link to="/login"><div>Guest</div></Link>
    } else {
        return <div>{currentUser}< Logout /></div>
    }
}

//TO-DO: Logout button
export function Logout() {
    async function logout() {
        await getJSON("logout")
        setUserAuth("false")
    }

    return <button onClick={logout}>logout</button>
}