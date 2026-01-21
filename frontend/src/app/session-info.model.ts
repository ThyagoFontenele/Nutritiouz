import { User } from './shared/user/user';

export interface SessionInfo {
  data: {
    user: User;
    today: Date;
  };
}
