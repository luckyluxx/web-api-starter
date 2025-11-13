import type { Auth } from "./interfaces/auth.types";

export class AuthService {
  // constructor(private readonly USER = userRepository()) { }

  login = (d: Auth) => {
    const { username, password } = d;

    // make base64 from value {username password} make it utf 8 too
    const token = Buffer.from(`${username}:${password}`).toString("base64");
    return {
      token: `Bearer ${token}`,
    };
  };
}
