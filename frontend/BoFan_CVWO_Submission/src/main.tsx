import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Routes, Route } from "react-router";
import './index.css'
import Header from './Header.tsx';
import Topiclist from './App.tsx'
import PostForm from './PostForm.tsx';
import Posts from './Posts.tsx';
import Register from './Register.tsx';
import Login from './Login.tsx';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={< Header />}>
          <Route path='/' element={<Topiclist />}></Route>
          <Route path='/posts/:topic_name' element={<Posts />}></Route>
        </Route>
        <Route path='/post_form' element={<PostForm />}></Route>
        <Route path='/register' element={<Register />} />
        <Route path='/login' element={<Login />} />
      </Routes>
    </BrowserRouter>
  </StrictMode>,
)
