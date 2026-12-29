import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Routes, Route } from "react-router";
import './index.css'
import Topiclist from './App.tsx'
import PostForm from './PostForm.tsx';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route path='/' element={<Topiclist />} />
        <Route path='/post_form' element={<PostForm />}></Route>
      </Routes>
    </BrowserRouter>
  </StrictMode>,
)
