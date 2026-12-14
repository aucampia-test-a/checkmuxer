package com.example.greeter;

/** Greets people by name. */
public final class Greeter {

  private Greeter() {}

  /**
   * Returns a greeting for name.
   *
   * @param name who to greet
   * @return the greeting
   */
  public static String greet(String name) {
    return "Hello, " + name + "!";
  }

  /**
   * Prints a greeting for the first argument, or for the world.
   *
   * @param args the command line
   */
  public static void main(String[] args) {
    System.out.println(greet(args.length > 0 ? args[0] : "world"));
  }
}
