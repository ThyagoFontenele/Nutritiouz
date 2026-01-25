import { User } from './user/user';

export interface SessionInfo {
  user: User;
  today: Date;
}
