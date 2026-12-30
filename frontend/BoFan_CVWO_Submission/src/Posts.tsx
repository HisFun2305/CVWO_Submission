import { useParams } from "react-router";

export default function Posts() {
    var topic = useParams()
    return <h2>{topic.topic_name}</h2>
}