import { createContext, useContext, useEffect, useState } from "react";
import api, { setAuthToken } from "../api";

const Session = createContext(null);
const tokenKey = "depa.session";

export async function load(path, signal) {
  const { data } = await api.get(path, { signal });
  return data?.data;
}

export async function submit(path, body = {}) {
  const { data } = await api.post(path, body);
  return data?.data;
}

export function errorMessage(error) {
  return error.response?.data?.error || "The service could not be reached. Try again.";
}

export function SessionProvider({ children }) {
  const [user, setUser] = useState(null);
  const [checking, setChecking] = useState(true);
  const [sessionError, setSessionError] = useState("");
  const [sessionCheck, setSessionCheck] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const token = sessionStorage.getItem(tokenKey);
    setAuthToken(token);
    if (!token) {
      setChecking(false);
      return;
    }
    api.get("/users/me", { signal: controller.signal }).then(({ data }) => {
      if (!controller.signal.aborted && sessionStorage.getItem(tokenKey) === token) setUser(data.data);
    }).catch((error) => {
      if (controller.signal.aborted || sessionStorage.getItem(tokenKey) !== token) return;
      if (error.response?.status === 401) {
        setAuthToken(null);
        sessionStorage.removeItem(tokenKey);
      } else {
        setSessionError("The workspace could not verify your session. Try again.");
      }
    }).finally(() => {
      if (!controller.signal.aborted) setChecking(false);
    });
    return () => controller.abort();
  }, [sessionCheck]);

  useEffect(() => {
    const id = api.interceptors.response.use(undefined, (error) => {
      const current = sessionStorage.getItem(tokenKey);
      if (error.response?.status === 401 && current && error.config?.headers?.Authorization === `Bearer ${current}`) {
        setAuthToken(null);
        sessionStorage.removeItem(tokenKey);
        setUser(null);
      }
      return Promise.reject(error);
    });
    return () => api.interceptors.response.eject(id);
  }, []);

  async function signIn(credentials) {
    const session = await submit("/auth/login", credentials);
    sessionStorage.setItem(tokenKey, session.token);
    setAuthToken(session.token);
    setUser(session.user);
    setSessionError("");
  }

  async function signOut() {
    try {
      await submit("/auth/logout");
    } catch (error) {
      if (error.response?.status !== 401) throw error;
    }
    clearSession();
  }

  function clearSession() {
    setAuthToken(null);
    sessionStorage.removeItem(tokenKey);
    setUser(null);
    setSessionError("");
  }

  function retrySession() {
    setChecking(true);
    setSessionError("");
    setSessionCheck((value) => value + 1);
  }

  return <Session.Provider value={{ user, checking, sessionError, retrySession, signIn, signOut, clearSession }}>{children}</Session.Provider>;
}

export function useSession() {
  return useContext(Session);
}
