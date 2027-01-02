import { useState, useEffect } from "react"
import { getJSON } from "./server.ts"
import { isStringArr } from "./models.ts";
import { Link } from "react-router";

export default function Topiclist() {
  const strings: string[] = [];
  const [response, setResponse] = useState(strings);
  useEffect( () => {
    var populateTopics = async () => {
      var topicList = await getJSON("topics")
      if (topicList !== null && isStringArr(topicList["topics"])) {
        setResponse(topicList["topics"])
      }
    };
    populateTopics() 
}, [setResponse])
  return <div>{response.map((topic) => <Link to={"posts/" + topic}><div key={topic}>{topic}</div></Link> )}</div>
}