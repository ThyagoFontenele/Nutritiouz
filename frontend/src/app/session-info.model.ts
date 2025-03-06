import { User } from './shared/user.model';

export interface SessionInfo {
  user: User;
  today: Date;
}
