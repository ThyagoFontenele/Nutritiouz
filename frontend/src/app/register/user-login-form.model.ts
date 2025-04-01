import { FormControl } from '@angular/forms';

export interface UserLoginForm {
  email: FormControl<string>;
  password: FormControl<string>;
  confirmPassword: FormControl<string>;
}
