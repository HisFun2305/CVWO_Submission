import { useState, useEffect } from "react"
import { getJSON, isStringArr } from "./server.ts"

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
  return <div>{response.map((topic) => <div key={topic}>{topic}</div>)}</div>
}