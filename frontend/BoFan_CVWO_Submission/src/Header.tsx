import { useLocation, Link, Outlet } from "react-router";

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
    var currentUser = localStorage.getItem("currentUser")
    if (currentUser == null) {
        return <Link to="/register"><div>Guest</div></Link> // TODO: change to log in
    } else {
        return <div>{currentUser}</div>
    }
}