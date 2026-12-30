import { useLocation, Link, Outlet } from "react-router";

export default function Header(){
    var location = useLocation()
    return <>
        <Link to="/post_form" state={{ "parent": location.pathname }}>
            <button>Post!</button>
        </Link>
        < Outlet />
    </>
}