export interface Greeter {
  greet(name: string): string;
}

export class GreetingService implements Greeter {
  greet(name: string): string {
    return "Hello " + name;
  }
}

export function welcome(name: string): string {
  return new GreetingService().greet(name);
}
