import { User } from './shared/user';

export interface SessionInfo {
  data: {
    user: User;
    today: Date;
  };
}
