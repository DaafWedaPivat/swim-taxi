# Swim Taxi Flowchart: HTML Eingaben/Anzeigen vs. Go Handler

```mermaid
flowchart LR
  %% =========================
  %% Frontend Views
  %% =========================
  subgraph FE[Frontend HTML Seiten]
    IDX[index.html\nLogin Formular]
    REG[register.html\nRegistrierung Formular]
    CAL[calendar.html\nKalender, Anmeldung, Chat]
    INS[insights.html\nStatistik Anzeige + Schuljahr Auswahl]
    KID[kinder.html\nKinder verwalten]
  end

  %% =========================
  %% Backend Router + Handlers
  %% =========================
  subgraph BE[Go Backend]
    MAIN[main.go\nHTTP Router + requireAuth]
    HREG[handleRegister]
    HLOG[handleLogin]
    HOUT[handleLogout]
    HME[handleMe]
    HCAL[handleCalendar]
    HSIGNROUTE[handleSignupRoute]
    HSIGN[handleSignup]
    HREM[handleRemoveSignup]
    HINS[handleInsights]
    HHIST[handleInsightsHistory]
    HALERT[handleAlerts]
    HCHAT[handleChat]
    HCHILD[handleChildren]
    HALLCH[handleAllChildren]
    HUPSIGNCH[handleUpdateSignupChildren]
    MOD[models.go\nDB Zugriff + Businesslogik]
  end

  %% =========================
  %% Datastore
  %% =========================
  DB[(MariaDB\nusers, driving_dates, signups,\nchildren, signup_children, school_years, messages)]

  %% =========================
  %% Index / Login
  %% =========================
  IDX -->|POST /api/login| MAIN --> HLOG --> MOD --> DB
  IDX -->|checkAuthRedirect + Session prüfen\nGET /api/me| MAIN --> HME --> MOD --> DB
  IDX -->|Erfolg: Anzeige Kalender| CAL

  %% =========================
  %% Register
  %% =========================
  REG -->|POST /api/register| MAIN --> HREG --> MOD --> DB
  REG -->|checkAuthRedirect\nGET /api/me| MAIN --> HME
  REG -->|Erfolg: Anzeige Kalender| CAL

  %% =========================
  %% Calendar: Anzeigen + Eingaben
  %% =========================
  CAL -->|Nutzer laden\nGET /api/me| MAIN --> HME
  CAL -->|Monat laden / wechseln\nGET /api/calendar| MAIN --> HCAL --> MOD --> DB
  CAL -->|Warnbanner\nGET /api/alerts| MAIN --> HALERT --> MOD --> DB
  CAL -->|Kinder für Modal\nGET /api/children + /api/children/all| MAIN --> HCHILD
  CAL -->|GET /api/children/all| MAIN --> HALLCH --> MOD --> DB

  CAL -->|Fahrdienst anmelden\nPOST /api/signup| MAIN --> HSIGNROUTE --> HSIGN --> MOD --> DB
  CAL -->|Abmelden\nDELETE /api/signup| MAIN --> HSIGNROUTE --> HREM --> MOD --> DB
  CAL -->|Nachricht senden\nPOST /api/chat| MAIN --> HCHAT --> MOD --> DB
  CAL -->|Nachrichten anzeigen\nGET /api/chat| MAIN --> HCHAT
  CAL -->|Logout\nPOST /api/logout| MAIN --> HOUT --> MOD --> DB

  %% =========================
  %% Insights: Anzeigen
  %% =========================
  INS -->|Nutzer laden\nGET /api/me| MAIN --> HME
  INS -->|Aktuelles/gewähltes Schuljahr\nGET /api/insights| MAIN --> HINS --> MOD --> DB
  INS -->|Historie + Dropdown\nGET /api/insights/history| MAIN --> HHIST --> MOD --> DB
  INS -->|Logout\nPOST /api/logout| MAIN --> HOUT

  %% =========================
  %% Kinder: Eingaben + Anzeigen
  %% =========================
  KID -->|Kinder anzeigen\nGET /api/children| MAIN --> HCHILD --> MOD --> DB
  KID -->|Kind hinzufügen\nPOST /api/children| MAIN --> HCHILD --> MOD --> DB
  KID -->|Kind entfernen\nDELETE /api/children| MAIN --> HCHILD --> MOD --> DB
  KID -->|Logout\nPOST /api/logout| MAIN --> HOUT

  %% Optional endpoint currently not used by HTML pages directly
  CAL -. optional .->|PUT /api/signup/children| MAIN --> HUPSIGNCH --> MOD --> DB
```

## Kurzinterpretation

- HTML Seiten senden Formulareingaben und UI Aktionen als API Calls.
- main.go verteilt alle API Requests auf die passenden Handler in handlers.go.
- handlers.go validiert Eingaben und ruft Datenfunktionen in models.go auf.
- models.go liest/schreibt in MariaDB und liefert die Daten zurück an die HTML Anzeige.
