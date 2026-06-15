# 1. Разработка концептуальных моделей статического уровня

## 1.1. Диаграмма пакетов и спецификация пакетов

Диаграмма пакетов и ее спецификация представлены на рисунке 25 и в таблице 20 соответственно

```mermaid
graph TD
    subgraph Frontend
        subgraph Views
            LoginView
            RegistrationView
            AllGroupsView
            GroupView
            CompairView
            ReportView
            UserProfileView
            AddGroupView
            AdminPanelView
            ServiceAccountsView
            AddServiceAccountView
        end
    end

    subgraph Backend
        subgraph Model
            Account
            UserAccount
            AdminAccount
            ServiceAccount
            ServiceAccountData
            Platform
            Group
            Stats
            Snapshot
            Report
        end

        subgraph Controllers
            AuthController
            AccountController
            ServiceAccountDataController
            PlatformController
            GroupController
            StatsController
            SnapshotController
            ReportController
        end

        subgraph Database
            DBConnection
            DBConfiguration
        end
    end

    Frontend --- Backend
    Model --- Controllers
    Model --- Database
```

Рисунок 1 – диаграмма пакетов

Таблица 1 – спецификация пакетов

<table>
  <thead>
    <tr>
        <th>Имя</th>
        <th>Пакет</th>
        <th>Список классов</th>
        <th>Список пакетов</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Frontend</td>
        <td>-</td>
        <td>-</td>
        <td>Views</td>
        <td>Фронтенд-</td>
    </tr>
  </tbody>
  <thead>
    <tr>
        <th colspan="4"> </th>
        <th>компоненты приложения</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Views</td>
        <td>Frontend</td>
        <td>LoginView, RegistrationView,<br/>AllGroupsView, GroupView,<br/>CompaireView, ReportView,<br/>UserProfileView, Ad-<br/>dGroupView, AdminPan-<br/>elView, ServiceAccountView,<br/>AddServiceAccoiuntView</td>
        <td>-</td>
        <td>Содержит страницы с динамически подгружаемым контентом для интерфейса пользователя</td>
    </tr>
    <tr>
        <td>Backend</td>
        <td>-</td>
        <td>-</td>
        <td>Model, Serializer, ViewSet, Database</td>
        <td>Бэкенд-компоненты приложения</td>
    </tr>
    <tr>
        <td>Model</td>
        <td>Backend</td>
        <td>Account, UserAccount, AdminAccount, ServiceAccount, ServiceAccountData, Platform, Group, Stats, Snapshot, HourSnapshot, DailySnapshot, Report</td>
        <td>-</td>
        <td>Модели для хранения данных</td>
    </tr>
    <tr>
        <td>Controller</td>
        <td>Backend</td>
        <td>AccountController,<br/>UserAccountController,<br/>AdminAccountController,<br/>ServiceAccountController,<br/>ServiceAccountDataController,<br/>PlatformController,<br/>GroupController,<br/>StatsController,<br/>SnapshotController,<br/>ReportController</td>
        <td> </td>
        <td>Содержит контроллеры для управления данными</td>
    </tr>
  </tbody>
</table>


## 1.2. Классовая диаграмма системы, спецификации классовой диаграммы, классов, атрибутов, операций, отношений между классами

Классовая диаграмма системы представлена рисунке 26

```mermaid
classDiagram
    class Account {
        -accountID: UUID
        -username: string
        -email: string
        -passwordHash: string
    }
    class AccountController {
        +addAccount(data): Account
        +deleteAccount(id): Boolean
        +editAccount(data): Account
        +getAccount(id): Account
    }
    class UserAccount {
        -userID: UUID
        -tgShortlink: string
        -vkShortlink: string
        -createdAt: DateTime
    }
    class ServiceAccount {
        -serviceAccountID: UUID
        -link: string
    }
    class ServiceAccountController {
        +addServiceAccount(data): ServiceAccount
        +editServiceAccount(data): Boolean
        +deleteServiceAccount(id): Boolean
        +getServiceAccount(id): ServiceAccount
    }
    class ServiceAccountData {
        -id: UUID
        -serviceKey: string
        -protectedKey: string
        -phoneNumber: string
    }
    class ServiceAccountDataController {
        +addData(data): ServiceAccountData
        +editData(data): Boolean
        +deleteData(id): Boolean
        +getData(id): ServiceAccountData
    }
    class Platform {
        -platformID: string
        -name: string
    }
    class PlatformController {
        +addPlatform(data): Platform
        +editPlatform(data): Boolean
        +deletePlatform(id): Boolean
        +getPlatform(id): Platform
    }
    class Group {
        -groupID: UUID
        -name: string
        -link: string
        -createdAt: DateTime
    }
    class GroupController {
        +addGroup(data): Group
        +deleteGroup(id): Boolean
        +editGroup(data): Group
        +getGroup(id): Group
    }
    class Stats {
        -statsID: UUID
        -repostCount: int
        -likesCount: int
        -viewsCount: int
        -participantsCount: int
        -coverage: int
    }
    class StatsController {
        +addStats(data): Stats
        +deleteStats(id): Boolean
        +getStats(id): Stats
        +editStats(data): Boolean
    }
    class Snapshot {
        -snapshotID: UUID
        -lastMessageID: int
        -timestamp: DateTime
        -type: string
    }
    class SnapshotController {
        +addSnapshot(data): Snapshot
        +deleteSnapshot(id): Boolean
        +getSnapshot(id): Snapshot
    }
    class Report {
        -reportID: UUID
        -filename: string
        -date: Date
        -filetype: string
        +generateReport(): Report
    }
    class ReportController {
        +addReport(data): Report
        +deleteReport(id): Boolean
        +getReport(id): Report
    }

    Account <|-- UserAccount
    Account <|-- ServiceAccount
    AccountController ..> Account
    ServiceAccountController ..> ServiceAccount
    ServiceAccount *-- ServiceAccountData
    ServiceAccountDataController ..> ServiceAccountData
    PlatformController ..> Platform
    Platform o-- Account
    GroupController ..> Group
    Group --|> Account
    StatsController ..> Stats
    SnapshotController ..> Snapshot
    Snapshot --|> Stats
    ReportController ..> Report
    Report ..> Snapshot
```

Рисунок 2 – классовая диаграмма

Спецификация классов представлена в таблице 21

Таблица 2 – спецификация классов

<table>
  <thead>
    <tr>
        <th>Имя класса/Файла</th>
        <th>Пакет</th>
        <th>Тип</th>
        <th>Степень доступности</th>
        <th>Множественность</th>
        <th>Сохраняемость</th>
        <th>Отношения</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Account</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Агрегация с Platform</td>
        <td>Содержит данные о всех аккаунтах системы</td>
    </tr>
    <tr>
        <td>AccountController</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от Account</td>
        <td>Позволяет выполнять действия с пользователями системы</td>
    </tr>
    <tr>
        <td>UserAccount</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Наследуется от Account</td>
        <td>Содержит данные о зарегистрированных пользователях системы</td>
    </tr>
    <tr>
        <td>AdminAccount</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Наследуется от Account</td>
        <td>Содержит данные об администраторе</td>
    </tr>
  </tbody>
  <thead>
    <tr>
        <th> </th>
        <th> </th>
        <th> </th>
        <th> </th>
        <th> </th>
        <th> </th>
        <th> </th>
        <th>системы</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>ServiceAc-count</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>-</td>
        <td>Содержит данные о добавленных в систему сервисных аккаунтах</td>
    </tr>
    <tr>
        <td>ServiceAc-countCon-troller</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от ServiceAc-count</td>
        <td>Позволяет выполнять действия с сервисными аккаунтами системы</td>
    </tr>
    <tr>
        <td>ServiceAc-countData</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Композиция с ServiceAc-count</td>
        <td>Содержит данные сервисных аккаунтов добавленных в систему</td>
    </tr>
    <tr>
        <td>ServiceAc-countData-Controller</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от ServiceAc-countData</td>
        <td>Позволяет выполнять действия с данными от сервисных аккаунтов</td>
    </tr>
    <tr>
        <td>Group</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>-</td>
        <td>Содержит данные о добавленных в систему группах</td>
    </tr>
    <tr>
        <td>GroupCon-troller</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от Group</td>
        <td>Позволяет выполнять действия с группами в системе</td>
    </tr>
    <tr>
        <td>Stats</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Композиция с Group, агрегация с Snapshot</td>
        <td>Содержит данные статистики для групп в системе</td>
    </tr>
    <tr>
        <td>StatsCon-troller</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от Stats</td>
        <td>Позволяет управлять данными статистики групп</td>
    </tr>
    <tr>
        <td>Snapshot</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Композиция с Group</td>
        <td>Содержит данные снимков состояния группы в определенный</td>
    </tr>
  </tbody>
  <tbody>
    <tr>
        <td>SnapshotController</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от Snapshot</td>
        <td>Позволяет управлять данными снимков состояний группы</td>
    </tr>
    <tr>
        <td>Report</td>
        <td>Model</td>
        <td>Сущность</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Композиция с Group</td>
        <td>Содержит данные отчетов по группам</td>
    </tr>
    <tr>
        <td>ReportController</td>
        <td>Controller</td>
        <td>Управляющий</td>
        <td>Частный</td>
        <td>1..*</td>
        <td>Сохраняется</td>
        <td>Зависимость от Report</td>
        <td>Позволяет управлять данными отчетов</td>
    </tr>
  </tbody>
</table>


Спецификация атрибутов представлена в таблице 22

Таблица 3 – спецификация атрибутов

<table>
  <thead>
    <tr>
      <th colspan="8">Название класса</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>Атрибут</td>
      <td>Тип</td>
      <td>Видимость</td>
      <td>Свойства</td>
      <td>Начально
е</td>
      <td>Минимал
ьное
значение</td>
      <td>Максим
альное
значени
е</td>
      <td>Описание</td>
    </tr>
    <tr>
      <td colspan="8">Account</td>
    </tr>
    <tr>
      <td>accoun-
tID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р аккаунта в
системе</td>
    </tr>
    <tr>
      <td>User-
name</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Юзернейм
пользователя</td>
    </tr>
    <tr>
      <td>Email</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Адрес
электронной
почты
пользователя</td>
    </tr>
    <tr>
      <td>pass-
word-
Hash</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Хэш пароля
пользователя</td>
    </tr>
    <tr>
      <td colspan="8">UserAccount</td>
    </tr>
    <tr>
      <td>userID</td>
      <td>String</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р
пользователя</td>
    </tr>
  </tbody>
    <tr>
      <td colspan="8">Account</td>
    </tr>
    <tr>
      <td>accoun-
tID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный идентификатор аккаунта в системе</td>
    </tr>
    <tr>
      <td>Username</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Юзернейм
пользователя</td>
    </tr>
    <tr>
      <td>Email</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Адрес электронной почты пользователя</td>
    </tr>
    <tr>
      <td>pass-
word-
Hash</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Хэш пароля
пользователя</td>
    </tr>
    <tr>
      <td colspan="8">UserAccount</td>
    </tr>
    <tr>
      <td>userID</td>
      <td>String</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р
пользователя</td>
    </tr>
  </tbody>
  <tbody>
    <tr>
      <td>tgShort
link</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт
пользователя
в Telegram</td>
    </tr>
    <tr>
      <td>vk-
Short-
link</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт
пользователя
во ВКонтакте</td>
    </tr>
    <tr>
      <td>create-
dAt</td>
      <td>Date</td>
      <td>Private</td>
      <td>Not null,
required,
default =
Date.To-
day()</td>
      <td>Date.To-
day()</td>
      <td>-</td>
      <td>-</td>
      <td>Время
регистрации
пользователя
в системе</td>
    </tr>
    <tr>
      <td colspan="8">ServiceAccount</td>
    </tr>
    <tr>
      <td>ser-
viceAc-
coun-
tID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р сервисного
аккаунта в
системе</td>
    </tr>
    <tr>
      <td>Link</td>
      <td>String</td>
      <td>Private</td>
      <td>Nit null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт на
коммуникаци
онной
платформе</td>
    </tr>
    <tr>
      <td colspan="8">ServiceAccountData</td>
    </tr>
    <tr>
      <td>Id</td>
      <td>String</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р данных
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>ser-
viceKe
y</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Сервисный
ключ для
сервисного
аккаунта
ВКонтакте</td>
    </tr>
    <tr>
      <td>protect-
edKey</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Защищенный
ключ для
сервисного
аккаунта
ВКонтакте</td>
    </tr>
    <tr>
      <td>pho-</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Номер</td>
    </tr>
  </tbody>
  <tbody>
    <tr>
      <td>tgShort
link</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт
пользователя
в Telegram</td>
    </tr>
    <tr>
      <td>vk-
Short-
link</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт
пользователя
во ВКонтакте</td>
    </tr>
    <tr>
      <td>create-
dAt</td>
      <td>Date</td>
      <td>Private</td>
      <td>Not null,
required,
default =
Date.To-
day()</td>
      <td>Date.To-
day()</td>
      <td>-</td>
      <td>-</td>
      <td>Время
регистрации
пользователя
в системе</td>
    </tr>
    <tr>
      <td colspan="8">ServiceAccount</td>
    </tr>
    <tr>
      <td>ser-
viceAc-
coun-
tID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р сервисного
аккаунта в
системе</td>
    </tr>
    <tr>
      <td>Link</td>
      <td>String</td>
      <td>Private</td>
      <td>Nit null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
аккаунт на
коммуникаци
онной
платформе</td>
    </tr>
    <tr>
      <td colspan="8">ServiceAccountData</td>
    </tr>
    <tr>
      <td>Id</td>
      <td>String</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р данных
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>ser-
viceKe
y</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Сервисный
ключ для
сервисного
аккаунта
ВКонтакте</td>
    </tr>
    <tr>
      <td>protect-
edKey</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Защищенный
ключ для
сервисного
аккаунта
ВКонтакте</td>
    </tr>
    <tr>
      <td>phoneNum</td>
      <td>String</td>
      <td>Private</td>
      <td>Null</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Номер телефона для сервисного аккаунта Telegram</td>
    </tr>
  </tbody>
<tbody>
    <tr>
      <td colspan="8">Platform</td>
    </tr>
    <tr>
      <td>plat-
formID</td>
      <td>String</td>
      <td>Private</td>
      <td>Primary
key, nit
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р платформы
в системе</td>
    </tr>
    <tr>
      <td>Name</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Название
платформы,
добавленной
в систему</td>
    </tr>
    <tr>
      <td colspan="8">Group</td>
    </tr>
    <tr>
      <td>groupI
D</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р группы в
системе</td>
    </tr>
    <tr>
      <td>Name</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Имя группы в
системе</td>
    </tr>
    <tr>
      <td>Link</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Ссылка на
группа на
коммуникаци
онной
платформе</td>
    </tr>
    <tr>
      <td>create-
dAt</td>
      <td>Date</td>
      <td>Private</td>
      <td>Not null,
required,
default =
Date.To-
day()</td>
      <td>Date.To-
day()</td>
      <td>-</td>
      <td>-</td>
      <td>Дата
добавления
группы в
систему</td>
    </tr>
    <tr>
      <td colspan="8">Stats</td>
    </tr>
    <tr>
      <td>statsID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р объекта
статистики
для группы</td>
    </tr>
    <tr>
      <td>repost-
Count</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Количество
репостов
группы</td>
    </tr>
    <tr>
      <td>likesCo
unt</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Количество
лайков группы</td>
    </tr>
  </tbody>
  <tbody>
    <tr>
      <td>views-
Count</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Количество
просмотров
группы</td>
    </tr>
    <tr>
      <td>partici-
pantsC
ount</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Количество
подписчиков
группы</td>
    </tr>
    <tr>
      <td>comm-
sCount</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Количество
комментариев
группы</td>
    </tr>
    <tr>
      <td>Cover-
age</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Охваты
группы</td>
    </tr>
    <tr>
      <td colspan="8">Snapshot</td>
    </tr>
    <tr>
      <td>snap-
shotID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р снимка
состояния
группы</td>
    </tr>
    <tr>
      <td>lastMes
sageID</td>
      <td>Int</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Идентификат
ор последнего
сообщения/за
писи группы</td>
    </tr>
    <tr>
      <td>Time-
stamp</td>
      <td>Date-
Time</td>
      <td>Private</td>
      <td>Not null,
required,
default =
Time.now(
)</td>
      <td>Time.now(
)</td>
      <td>0</td>
      <td>-</td>
      <td>Временная
метка
снапшота</td>
    </tr>
    <tr>
      <td>Type</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Тип снапшота</td>
    </tr>
    <tr>
      <td>Report</td>
      <td></td>
      <td></td>
      <td></td>
      <td></td>
      <td></td>
      <td></td>
      <td></td>
    </tr>
    <tr>
      <td>repor-
tID</td>
      <td>UUID</td>
      <td>Private</td>
      <td>Primary
key, not
null, re-
quired</td>
      <td>-</td>
      <td>0</td>
      <td>-</td>
      <td>Уникальный
идентификато
р отчета в
системе</td>
    </tr>
    <tr>
      <td>File-
name</td>
      <td>String</td>
      <td>Private</td>
      <td>Not null,
required</td>
      <td>-</td>
      <td>-</td>
      <td>-</td>
      <td>Имя файла
отчета</td>
    </tr>
  </tbody>
    <tbody>
    <tr>
        <td>Date</td>
        <td>Date</td>
        <td>Private</td>
        <td>Not null,<br/>required,<br/>default =<br/>Date.Today()</td>
        <td>Date.Today()</td>
        <td>-</td>
        <td>-</td>
        <td>Дата<br/>формирования отчета</td>
    </tr>
    <tr>
        <td>File-type</td>
        <td>String</td>
        <td>Private</td>
        <td>Not null,<br/>required</td>
        <td>-</td>
        <td>-</td>
        <td>-</td>
        <td>Тип файла<br/>отчета</td>
    </tr>
  </tbody>
</table>


Спецификация операций показана в таблице 23

Таблица 4 – спецификация операций

<table>
  <thead>
    <tr>
      <th colspan="7">Название</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>Имя</td>
      <td>Возвращает</td>
      <td>Парамет
ры</td>
      <td>Видимость</td>
      <td>Классифи
кация</td>
      <td>Свойства</td>
      <td>Описание</td>
    </tr>
    <tr>
      <td colspan="7">AccountController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>account</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
аккаунт в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>account</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
аккаунта</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
аккаунт</td>
    </tr>
    <tr>
      <td>get</td>
      <td>account</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
конкретный
аккаунт</td>
    </tr>
    <tr>
      <td colspan="7">ServiceAccountController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>serviceAccount</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
сервисный
аккаунт в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>serviceAccount</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
сервисный
аккаунт</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
сервисный
аккаунт</td>
    </tr>
    <tr>
      <td colspan="7">ServiceAccountDataController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>serviceAccountData</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
данные
сервисного
аккаунта в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>serviceAccountData</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик</td>
      <td>Процедура</td>
      <td>Изменяет</td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th colspan="7">Название</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>Имя</td>
      <td>Возвращает</td>
      <td>Парамет
ры</td>
      <td>Видимость</td>
      <td>Классифи
кация</td>
      <td>Свойства</td>
      <td>Описание</td>
    </tr>
    <tr>
      <td colspan="7">AccountController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>account</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
аккаунт в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>account</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
аккаунта</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
аккаунт</td>
    </tr>
    <tr>
      <td>get</td>
      <td>account</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
конкретный
аккаунт</td>
    </tr>
    <tr>
      <td colspan="7">ServiceAccountController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>serviceAccount</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
сервисный
аккаунт в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>serviceAccount</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
сервисный
аккаунт</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
сервисный
аккаунт</td>
    </tr>
    <tr>
      <td colspan="7">ServiceAccountDataController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>serviceAccountData</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
данные
сервисного
аккаунта в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>serviceAccountData</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик</td>
      <td>Процедура</td>
      <td>Изменяет</td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th></th>
      <th></th>
      <th></th>
      <th></th>
      <th>атор</th>
      <th></th>
      <th>данные
сервисного
аккаунта</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td colspan="7">PlatformController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>platform</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
платформу в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>platform</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
платформы в
системе</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
платформу из
системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
платформу</td>
    </tr>
    <tr>
      <td colspan="7">GroupController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>group</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
группу в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>group</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные группы
в системе</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет группу
из системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
группу</td>
    </tr>
    <tr>
      <td colspan="7">StatsController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>stats</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
объект
статистики в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>stats</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
статистики</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
данные
статистики</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
данные
статистики</td>
    </tr>
    <tr>
      <td colspan="7">SnapshotController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>snapshot</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик</td>
      <td>Процедура</td>
      <td>Добавляет</td>
    </tr>
  </tbody>
</table>
<table>
  <thead>
    <tr>
      <th></th>
      <th></th>
      <th></th>
      <th></th>
      <th>атор</th>
      <th></th>
      <th>данные
сервисного
аккаунта</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
данные
сервисного
аккаунта</td>
    </tr>
    <tr>
      <td colspan="7">PlatformController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>platform</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
платформу в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>platform</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
платформы в
системе</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
платформу из
системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
платформу</td>
    </tr>
    <tr>
      <td colspan="7">GroupController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>group</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
группу в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>group</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные группы
в системе</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет группу
из системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
группу</td>
    </tr>
    <tr>
      <td colspan="7">StatsController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>stats</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
объект
статистики в
систему</td>
    </tr>
    <tr>
      <td>edit</td>
      <td>stats</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
статистики</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
данные
статистики</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
данные
статистики</td>
    </tr>
    <tr>
      <td colspan="7">SnapshotController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>snapshot</td>
      <td>data</td>
      <td>public</td>
      <td>Модификатор</td>
      <td>Процедура</td>
      <td>Добавляет снапшот в систему</td>
    </tr>
  </tbody>
  <tbody>
    <tr>
      <td>edit</td>
      <td>snapshot</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
снапшота</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
снапшот из
системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
снапшот</td>
    </tr>
    <tr>
      <td colspan="7">ReportController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>report</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
отчет в систему</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет отчет</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
отчет</td>
    </tr>
    <tr>
      <td colspan="7">Report</td>
    </tr>
    <tr>
      <td>generate</td>
      <td>report</td>
      <td>-</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Создает отчет</td>
    </tr>
  </tbody>
</table>


## 1.3.Диаграмма объектов

Диаграмма объектов представлена на рисунке 27

```mermaid
classDiagram
    class Account {
        -accountID: 1
        -username: ilya3052
        -email: ilya3052@ipopadin.ru
        -passwordHash: p@ssw0rdh@sh
    }

    class Platform {
        -platformID: 1
        -name: Telegram
    }

    class UserAccount {
        -userID: 1
        -tgShortlink: ip5535
        -vkShortlink: ip5535
        -createdAt: 18.11.2025
    }

    class ServiceAccount {
        -serviceAccountID: 1
        -link: https://vk.com/app51943700
    }

    class ServiceAccountData {
        -id: 1
        -serviceKey: ahdkfh51jd6
        -protectedKey: fjsa8912h4nf78$
        -phoneNumber: 79205189704
    }

    class Group {
        -groupID: 1
        -name: ЛГТУ
        -link: https://vk.com/infolgtu
        -createdAt: 18.11.2025
    }

    class Stats {
        -statsID: 1
        -repostCount: 150
        -likesCount: 225
        -viewsCount: 1043
        -participantsCount: 12878
        -coverage: 6571
    }

    class Snapshot {
        -snapshotID: 1
        -lastMessageID: 12076
        -timestamp: 18.11.2025 00:00:00
        -type: Daily
    }

    class Report {
        -reportID: 1
        -filename: ЛГТУ.VK.18-11-2025
        -date: 18.11.2025
        -filetype: pdf
        +generateReport(): Report
    }

    Account <|-- UserAccount
    Account <|-- ServiceAccount
    Platform "1" --o "*" UserAccount
    ServiceAccount "1" --* "1" ServiceAccountData
    UserAccount "1" --* "*" Group
    Group "1" --* "*" Stats
    Group "1" --* "*" Snapshot
    Group "1" --* "*" Report
```

Рисунок 3 – диаграмма объектов

<table>
  <thead>
    <tr>
      <th></th>
      <th></th>
      <th></th>
      <th></th>
      <th>атор</th>
      <th></th>
      <th>снапшот в
систему</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>edit</td>
      <td>snapshot</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Изменяет
данные
снапшота</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет
снапшот из
системы</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
снапшот</td>
    </tr>
    <tr>
      <td colspan="7">ReportController</td>
    </tr>
    <tr>
      <td>add</td>
      <td>report</td>
      <td>data</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Добавляет
отчет в систему</td>
    </tr>
    <tr>
      <td>delete</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Удаляет отчет</td>
    </tr>
    <tr>
      <td>get</td>
      <td>boolean</td>
      <td>id</td>
      <td>public</td>
      <td>Селектор</td>
      <td>Процедура</td>
      <td>Возвращает
отчет</td>
    </tr>
    <tr>
      <td colspan="7">Report</td>
    </tr>
    <tr>
      <td>generate</td>
      <td>report</td>
      <td>-</td>
      <td>public</td>
      <td>Модифик
атор</td>
      <td>Процедура</td>
      <td>Создает отчет</td>
    </tr>
  </tbody>
</table>