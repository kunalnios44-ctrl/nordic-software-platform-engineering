# Database

The application currently uses in-process policy rules and structured audit logs; it does not connect to a database. The PostgreSQL migration below establishes a versioned starting schema for a future persistence integration and is not applied by the application today.

Run migrations only through an explicitly selected migration tool and environment. Review forward and rollback plans before production execution.
