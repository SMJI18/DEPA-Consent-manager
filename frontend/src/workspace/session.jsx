import { createContext, useContext, useEffect, useState } from "react";
import api, { setAuthToken } from "../api";

const Session = createContext(null);
const tokenKey = "depa.session";

export async function load(path) {
  const { data } = await api.get(path);
  return data.data;
}

export async function submit(path, body = {}) {
  const { data } = await api.post(path, body);
  return data.data;
}

export function errorMessage(error) {
  return error.response?.data?.error || "The service could not be reached. Try again.";
}

export function SessionProvider({ children }) {
  const [user, setUser] = useState(null);
  const [checking, setChecking] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    const token = sessionStorage.getItem(tokenKey);
    setAuthToken(token);
    if (!token) {
      setChecking(false);
      return;
    }
    api.get("/users/me", { signal: controller.signal }).then(({ data }) => {
      setUser(data.data);
    }).catch((error) => {
      if (error.response?.status === 401) {
        setAuthToken(null);
        sessionStorage.removeItem(tokenKey);
      }
    }).finally(() => {
      if (!controller.signal.aborted) setChecking(false);
    });
    return () => controller.abort();
  }, []);

  async function signIn(credentials) {
    const session = await submit("/auth/login", credentials);
    sessionStorage.setItem(tokenKey, session.token);
    setAuthToken(session.token);
    setUser(session.user);
  }

  function signOut() {
    setAuthToken(null);
    sessionStorage.removeItem(tokenKey);
    setUser(null);
  }

  return <Session.Provider value={{ user, checking, signIn, signOut }}>{children}</Session.Provider>;
}

export function useSession() {
  return useContext(Session);
}
