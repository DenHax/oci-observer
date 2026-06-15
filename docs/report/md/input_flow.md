# 1. Разработка динамических моделей классового уровня

## 1.1. Диаграмма кооперации, спецификация диаграммы кооперации

Диаграмма кооперации описывает, как именно объекты системы взаимодействуют при выполнении одного сценария. В отличие от диаграммы последовательности, она акцентирует внимание на структуре связей между объектами и нумерации сообщений, отражающих порядок обращения.

**Авторизация пользователя**

Сценарий использования: пользователь вводит логин и пароль, система проверяет данные и возвращает результат авторизации

Диаграмма кооперации процесса авторизации представлена на рисунке 28

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant LV as LoginView (Boundary Object)
    participant AC as AuthController (Control Object)
    participant U as User (Entity Object)

    P->>LV: Ввод логина и пароля
    LV->>AC: Передача данных
    AC->>U: Поиск пользователя по логину
    U-->>AC: Возврат данных пользователя
    AC-->>LV: Успех/ошибка
```

Рисунок 1 – диаграмма кооперации процесса авторизации

Спецификация диаграммы кооперации процесса авторизации показана в таблице 24

Таблица 1 – спецификация диаграммы кооперации

<table>
  <tr>
    <th>
      Показатель
    </th>
    <th>
      Значение
    </th>
  </tr>
  <tr>
    <td>
      Количество элементов (объектов-прототипов)
    </td>
    <td>
      4
    </td>
  </tr>
  <tr>
    <td>
      Количество связей (сообщений)
    </td>
    <td>
      5
    </td>
  </tr>
  <tr>
    <td>
      Топология
    </td>
    <td>
      Линейная черезAuthController
    </td>
  </tr>
  <tr>
    <td>
      Описание
    </td>
    <td>
      Диаграмма отражает ввод и проверку данных пользователя для авторизации
    </td>
  </tr>
</table>


## Добавление группы

Сценарий использования: пользователь вводит данные группы для добавления, система запрашивает данные у внешних источников и возвращает результат добавления

Диаграмма кооперации процесса добавления группы показана на рисунке 29

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant AGV as AddGroupView(Boundary Object)
    participant GC as GroupController(Control Object)
    participant G as Group(Entity Object)

    P->>AGV: Ввод данных группы
    AGV->>GC: Передача данных
    GC->>GC: Запрос данныху внешнихисточников
    GC->>G: Создание объекта группы
    G-->>GC: Успех/ошибка
    GC-->>AGV: Успех/ошибка
```

Рисунок 2 – диаграмма кооперации процесса добавления группы

Диаграмма кооперации процесса добавления группы показана в таблице 25

Таблица 2 – спецификация диаграммы кооперации

<table>
  <tr>
    <th>
      Показатель
    </th>
    <th>
      Значение
    </th>
  </tr>
  <tr>
    <td>
      Количество элементов (объектов-прототипов)
    </td>
    <td>
      4
    </td>
  </tr>
  <tr>
    <td>
      Количество связей (сообщений)
    </td>
    <td>
      6
    </td>
  </tr>
  <tr>
    <td>
      Топология
    </td>
    <td>
      Центрированная вокругGroupController
    </td>
  </tr>
  <tr>
    <td>
      Описание
    </td>
    <td>
      Диаграмма отражает ввод и проверку данных для добавления группы в системе
    </td>
  </tr>
</table>

## Формирование отчета

Сценарий использования: пользователь выбирает тип отчета, система запрашивает данные о группах для формирования отчета и возвращает пользователю в удобном формате.

Диаграмма кооперации процесса формирования отчета показана на рисунке 30

<table>
  <tr>
    <th>
      <p>Показатель</p>
    </th>
    <th>
      <p>Значение</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>Количество элементов (объектов-прототипов)</p>
    </td>
    <td>
      <p>4</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Количество связей (сообщений)</p>
    </td>
    <td>
      <p>6</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Топология</p>
    </td>
    <td>
      <p>Центрированная вокругGroupController</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Описание</p>
    </td>
    <td>
      <p>Диаграмма отражает ввод и проверку данных для добавления группы в системе</p>
    </td>
  </tr>
</table>

```mermaid
sequenceDiagram
    participant Пользователь
    participant ReportView as ReportView(Boundary Object)
    participant ReportController as ReportController(Control Object)
    participant Group as Group(Entity Object)
    participant Report as Report(Entity Object)

    Пользователь->>ReportView: Выбор типа отчета и периода
    ReportView->>ReportController: Запрос отчета
    ReportController->>Group: Запрос данных о группах
    Group-->>ReportController: Передача данных о группах
    ReportController->>Report: Формирование отчета
    ReportController-->>ReportView: Возврат отчета
```

Рисунок 3 – диаграмма кооперации процесса формирования отчета

Спецификация диаграммы кооперации процесса формирования отчета показана в таблице 26

Таблица 3 – спецификация диаграммы кооперации

<table>
  <tr>
    <th>
      Показатель
    </th>
    <th>
      Значение
    </th>
  </tr>
  <tr>
    <td>
      Количество элементов (объектов-прототипов)
    </td>
    <td>
      5
    </td>
  </tr>
  <tr>
    <td>
      Количество связей (сообщений)
    </td>
    <td>
      6
    </td>
  </tr>
  <tr>
    <td>
      Топология
    </td>
    <td>
      Центрированная вокругReportController
    </td>
  </tr>
  <tr>
    <td>
      Описание
    </td>
    <td>
      Диаграмма отражает процесс запроса данных и формирования отчета о конкретной группе
    </td>
  </tr>
</table>

# Просмотр информации о группе

Сценарий использования: пользователь выбирает группу, данные о которой хочет просмотреть, система запрашивает данные о группе из базы и возвращает пользователю в удобочитаемом виде.

Диаграмма кооперации процесса просмотра информации о группе показана на рисунке 31

<table>
  <tr>
    <th>
      <p>Показатель</p>
    </th>
    <th>
      <p>Значение</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>Количество элементов (объектов-прототипов)</p>
    </td>
    <td>
      <p>5</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Количество связей (сообщений)</p>
    </td>
    <td>
      <p>6</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Топология</p>
    </td>
    <td>
      <p>Центрированная вокругReportController</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Описание</p>
    </td>
    <td>
      <p>Диаграмма отражает процесс запроса данных и формирования отчета о конкретной группе</p>
    </td>
  </tr>
</table>

```mermaid
sequenceDiagram
    participant Пользователь
    participant AllGroupView as AllGroupView(Boundary Object)
    participant GroupView as GroupView(Boundary Object)
    participant GroupController as GroupController(Control Object)
    participant Group as Group(Entity Object)

    Пользователь->>AllGroupView: Показать все группы
    Пользователь->>GroupController: Показать конкретную группу
    GroupController->>Group: Запрос данных о группе
    Group-->>GroupController: Данные о группе
    GroupController-->>GroupView: Информация о группе
```

Рисунок 4 – диаграмма кооперации просмотра информации о группе

Спецификация диаграммы кооперации процесса просмотра информации о группе показана в таблице 27

Таблица 4 – спецификация диаграммы кооперации

<table>
  <tr>
    <th>
      Показатель
    </th>
    <th>
      Значение
    </th>
  </tr>
  <tr>
    <td>
      Количество элементов (объектов-прототипов)
    </td>
    <td>
      5
    </td>
  </tr>
  <tr>
    <td>
      Количество связей (сообщений)
    </td>
    <td>
      5
    </td>
  </tr>
  <tr>
    <td>
      Топология
    </td>
    <td>
      Линейная черезGroupController
    </td>
  </tr>
  <tr>
    <td>
      Описание
    </td>
    <td>
      Диаграмма отражаетзапрос данных на отображение информации о группе
    </td>
  </tr>
</table>

## 1.2. Диаграмма последовательности сообщений, спецификация объектов и сообщений

Диаграмма последовательности позволяет показать, временную последовательность обмена сообщениями между объектами системы при выполнении конкретного варианта использования. Она хорошо иллюстрирует, какие вызовы происходят, в каком порядке и кто их инициирует.

### Авторизация пользователя

Диаграмма последовательности сообщений процесса авторизации пользователя показана на рисунке 32

<table>
  <tr>
    <th>
      <p>Показатель</p>
    </th>
    <th>
      <p>Значение</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>Количество элементов (объектов-прототипов)</p>
    </td>
    <td>
      <p>5</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Количество связей (сообщений)</p>
    </td>
    <td>
      <p>5</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Топология</p>
    </td>
    <td>
      <p>Линейная черезGroupController</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Описание</p>
    </td>
    <td>
      <p>Диаграмма отражаетзапрос данных на отображение информации о группе</p>
    </td>
  </tr>
</table>

```mermaid
sequenceDiagram
    participant Пользователь
    participant LoginView as LoginView(Boundary Object)
    participant AuthController as AuthController(Control Object)
    participant User as User(Entity Object)

    Пользователь->>LoginView: inputCredentials(login, password)
    LoginView->>AuthController: validate(login, password)
    AuthController->>User: findUser(login)
    User-->>AuthController: user | null
    AuthController-->>LoginView: showSuccess() | showError()
```

Рисунок 5 – последовательность сообщений процесса авторизации пользователя

Спецификации объектов и сообщений последовательности сообщений процесса авторизации пользователя показаны в таблицах 28-29

Таблица 5 – спецификация объектов

<table>
  <tr>
    <th>
      Имя объекта
    </th>
    <th>
      Класс
    </th>
    <th>
      Инициируемые сообщения
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      Пользователь
    </td>
    <td>
      Актер
    </td>
    <td>
      inputCredentials
    </td>
    <td>
      Ввод логина и пароля
    </td>
  </tr>
  <tr>
    <td>
      LoginView
    </td>
    <td>
      Boundary
    </td>
    <td>
      validate
    </td>
    <td>
      Передача данных в контроллер
    </td>
  </tr>
  <tr>
    <td>
      AuthController
    </td>
    <td>
      Control
    </td>
    <td>
      findUser
    </td>
    <td>
      Проверка подлинности данных
    </td>
  </tr>
  <tr>
    <td>
      User
    </td>
    <td>
      Entity
    </td>
    <td>
      -
    </td>
    <td>
      Хранит данные о пользователях
    </td>
  </tr>
</table>

Таблица 6 – спецификация сообщений

<table>
  <tr>
    <th>
      №
    </th>
    <th>
      Операция
    </th>
    <th>
      Возврат
    </th>
    <th>
      Параметры
    </th>
    <th>
      Тип
    </th>
    <th>
      Отправитель
    </th>
    <th>
      Получатель
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      1
    </td>
    <td>
      inputCredentials
    </td>
    <td>
      void
    </td>
    <td>
      login, password
    </td>
    <td>
      call
    </td>
    <td>
      Пользователь
    </td>
    <td>
      LoginView
    </td>
    <td>
      Ввод данных
    </td>
  </tr>
  <tr>
    <td>
      2
    </td>
    <td>
      validate
    </td>
    <td>
      bool
    </td>
    <td>
      login, password
    </td>
    <td>
      call
    </td>
    <td>
      loginView
    </td>
    <td>
      AuthController
    </td>
    <td>
      Проверка данных
    </td>
  </tr>
  <tr>
    <td>
      3
    </td>
    <td>
      findUser
    </td>
    <td>
      user | null
    </td>
    <td>
      login
    </td>
    <td>
      call
    </td>
    <td>
      AuthController
    </td>
    <td>
      User
    </td>
    <td>
      Поиск пользователя
    </td>
  </tr>
  <tr>
    <td>
      4
    </td>
    <td>
      Возврат
    </td>
    <td>
      user | null
    </td>
    <td>
      -
    </td>
    <td>
      return
    </td>
    <td>
      User
    </td>
    <td>
      AuthController
    </td>
    <td>
      Результат поиска
    </td>
  </tr>
  <tr>
    <th>
      5
    </th>
    <th>
      showSuccess
    </th>
    <th>
      void
    </th>
    <th>
      -
    </th>
    <th>
      call
    </th>
    <th>
      AuthController
    </th>
    <th>
      LoginView
    </th>
    <th>
      Сообщение об успешном входе
    </th>
  </tr>
  <tr>
    <td>
      6
    </td>
    <td>
      showError
    </td>
    <td>
      void
    </td>
    <td>
      -
    </td>
    <td>
      call
    </td>
    <td>
      AuthController
    </td>
    <td>
      LoginView
    </td>
    <td>
      Сообщение об ошибке при входе
    </td>
  </tr>
</table>


## Добавление группы

Диаграмма последовательности сообщений процесса добавления группы в систему показана на рисунке 6

```mermaid
sequenceDiagram
    participant Пользователь
    participant GroupView as GroupView(Boundary Object)
    participant AddGroupView as AddGroupView(Boundary Object)
    participant GroupController as GroupController(Control Object)
    participant Group as Group(Entity Object)

    Пользователь->>AddGroupView: inputGroupData(groupData)
    AddGroupView->>GroupController: addGroup(groupData)
    GroupController->>GroupController: getGroupInfo(groupData)
    GroupController->>Group: saveGroup(group, info)
    Group-->>GroupController: group | null
    GroupController-->>GroupView: showGroup(group) | showError()
```

Рисунок 6 – диаграмма последовательности сообщений процесса добавления группы

Спецификация объектов и сообщений последовательности сообщений процесса добавления группы в систему показаны в таблицах 30-31

Таблица 7 – спецификация объектов

<table>
  <tr>
    <th>
      Имя объекта
    </th>
    <th>
      Класс
    </th>
    <th>
      Инициируемые сообщения
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      Пользователь
    </td>
    <td>
      Актер
    </td>
    <td>
      inputGroupData
    </td>
    <td>
      Ввод данных добавляемой группы
    </td>
  </tr>
  <tr>
    <td>
      AddGroupView
    </td>
    <td>
      Boundary
    </td>
    <td>
      addGroup
    </td>
    <td>
      Передача данных в контроллер
    </td>
  </tr>
  <tr>
    <td>
      GroupController
    </td>
    <td>
      Control
    </td>
    <td>
      getGroupInfo,saveGroup
    </td>
    <td>
      Запрос данных группы из внешних источников и сохранение данных
    </td>
  </tr>
</table>

  <tr>
    <th>
      <p>5</p>
    </th>
    <th>
      <p>showSuccess</p>
    </th>
    <th>
      <p>void</p>
    </th>
    <th>
      <p>-</p>
    </th>
    <th>
      <p>call</p>
    </th>
    <th>
      <p>AuthController</p>
    </th>
    <th>
      <p>LoginView</p>
    </th>
    <th>
      <p>Сообщение об успешном входе</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>6</p>
    </td>
    <td>
      <p>showError</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>AuthController</p>
    </td>
    <td>
      <p>LoginView</p>
    </td>
    <td>
      <p>Сообщение об ошибке при входе</p>
    </td>
  </tr>
</table>




<table>
  <tr>
    <th>
      <p>Имя объекта</p>
    </th>
    <th>
      <p>Класс</p>
    </th>
    <th>
      <p>Инициируемые сообщения</p>
    </th>
    <th>
      <p>Описание</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>Пользователь</p>
    </td>
    <td>
      <p>Актер</p>
    </td>
    <td>
      <p>inputGroupData</p>
    </td>
    <td>
      <p>Ввод данных добавляемой группы</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>AddGroupView</p>
    </td>
    <td>
      <p>Boundary</p>
    </td>
    <td>
      <p>addGroup</p>
    </td>
    <td>
      <p>Передача данных в контроллер</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Control</p>
    </td>
    <td>
      <p>getGroupInfo,saveGroup</p>
    </td>
    <td>
      <p>Запрос данных группы из внешних источников и сохранение данных</p>
    </td>
  </tr>
</table>

<table>
  <tr>
    <th>
      Group
    </th>
    <th>
      Entity
    </th>
    <th>
      -
    </th>
    <th>
      Хранит данные о группах
    </th>
  </tr>
</table>

Таблица 8 – спецификация сообщения

<table>
  <tr>
    <th>
      №
    </th>
    <th>
      Операция
    </th>
    <th>
      Возврат
    </th>
    <th>
      Параметры
    </th>
    <th>
      Тип
    </th>
    <th>
      Отправитель
    </th>
    <th>
      Получатель
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      1
    </td>
    <td>
      inputGroupData
    </td>
    <td>
      void
    </td>
    <td>
      groupData
    </td>
    <td>
      call
    </td>
    <td>
      Пользователь
    </td>
    <td>
      AddGroupView
    </td>
    <td>
      Ввод данных
    </td>
  </tr>
  <tr>
    <td>
      2
    </td>
    <td>
      addGroup
    </td>
    <td>
      void
    </td>
    <td>
      groupData
    </td>
    <td>
      call
    </td>
    <td>
      AddGroupView
    </td>
    <td>
      GroupController
    </td>
    <td>
      Передача данных в контроллер
    </td>
  </tr>
  <tr>
    <td>
      3
    </td>
    <td>
      getGroupInfo
    </td>
    <td>
      groupInfo
    </td>
    <td>
      groupData
    </td>
    <td>
      сall
    </td>
    <td>
      GroupController
    </td>
    <td>
      GroupController
    </td>
    <td>
      Запрос данных о группе с платформы
    </td>
  </tr>
  <tr>
    <td>
      4
    </td>
    <td>
      saveGroup
    </td>
    <td>
      group| null
    </td>
    <td>
      group, info
    </td>
    <td>
      call
    </td>
    <td>
      GroupController
    </td>
    <td>
      Group
    </td>
    <td>
      Сохраняет запись о группе в системе
    </td>
  </tr>
  <tr>
    <td>
      5
    </td>
    <td>
      Возврат
    </td>
    <td>
      group | null
    </td>
    <td>
      -
    </td>
    <td>
      return
    </td>
    <td>
      Group
    </td>
    <td>
      GroupController
    </td>
    <td>
      Результат добавления
    </td>
  </tr>
  <tr>
    <td>
      6
    </td>
    <td>
      showGroup
    </td>
    <td>
      void
    </td>
    <td>
      group
    </td>
    <td>
      call
    </td>
    <td>
      GroupController
    </td>
    <td>
      GroupView
    </td>
    <td>
      Показ добавленной группы
    </td>
  </tr>
  <tr>
    <td>
      7
    </td>
    <td>
      showError
    </td>
    <td>
      void
    </td>
    <td>
      group
    </td>
    <td>
      call
    </td>
    <td>
      GroupController
    </td>
    <td>
      GroupView
    </td>
    <td>
      Показ сообщения об ошибке
    </td>
  </tr>
</table>

# Формирование отчета

Диаграмма последовательности сообщений процесса формирования отчета показана на рисунке 34

<table>
  <tr>
    <th>
      <p>Group</p>
    </th>
    <th>
      <p>Entity</p>
    </th>
    <th>
      <p>-</p>
    </th>
    <th>
      <p>Хранит данные о группах</p>
    </th>
  </tr>
</table>




<table>
  <tr>
    <th>
      <p>№</p>
    </th>
    <th>
      <p>Операция</p>
    </th>
    <th>
      <p>Возврат</p>
    </th>
    <th>
      <p>Параметры</p>
    </th>
    <th>
      <p>Тип</p>
    </th>
    <th>
      <p>Отправитель</p>
    </th>
    <th>
      <p>Получатель</p>
    </th>
    <th>
      <p>Описание</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>1</p>
    </td>
    <td>
      <p>inputGroupData</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>Пользователь</p>
    </td>
    <td>
      <p>AddGroupView</p>
    </td>
    <td>
      <p>Ввод данных</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>2</p>
    </td>
    <td>
      <p>addGroup</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>AddGroupView</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Передача данных в контроллер</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>3</p>
    </td>
    <td>
      <p>getGroupInfo</p>
    </td>
    <td>
      <p>groupInfo</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>сall</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Запрос данных о группе с платформы</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>4</p>
    </td>
    <td>
      <p>saveGroup</p>
    </td>
    <td>
      <p>group| null</p>
    </td>
    <td>
      <p>group, info</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>Сохраняет запись о группе в системе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>5</p>
    </td>
    <td>
      <p>Возврат</p>
    </td>
    <td>
      <p>group | null</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>return</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Результат добавления</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>6</p>
    </td>
    <td>
      <p>showGroup</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>group</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>GroupView</p>
    </td>
    <td>
      <p>Показ добавленной группы</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>7</p>
    </td>
    <td>
      <p>showError</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>group</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>GroupView</p>
    </td>
    <td>
      <p>Показ сообщения об ошибке</p>
    </td>
  </tr>
</table>

```mermaid
sequenceDiagram
    participant Пользователь
    participant ReportView as ReportView(Boundary Object)
    participant ReportController as ReportController(Control Object)
    participant Group as Group(Entity Object)
    participant Report as Report(Entity Object)

    Пользователь->>ReportView: inputReportPeriod
    ReportView->>ReportController: generateReport(period, group)
    ReportController->>Group: getGroupData(group)
    Group-->>ReportController: groupData
    ReportController->>Report: createReport(groupData)
    ReportController-->>ReportView: showReport(report)
```

Рисунок 7 – диаграмма последовательности сообщений процесса формирования отчета

Спецификация объектов и сообщений последовательности сообщений процесса формирования отчета показаны в таблицах 32-33

Таблица 9 – спецификация объектов

<table>
  <tr>
    <th>
      Имя объекта
    </th>
    <th>
      Класс
    </th>
    <th>
      Инициируемые сообщения
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      Пользователь
    </td>
    <td>
      Актер
    </td>
    <td>
      inputReportPeriod
    </td>
    <td>
      Ввод периода для формирования отчета
    </td>
  </tr>
  <tr>
    <td>
      ReportView
    </td>
    <td>
      Boundary
    </td>
    <td>
      generateReport
    </td>
    <td>
      Передача данных в контроллер
    </td>
  </tr>
  <tr>
    <td>
      ReportController
    </td>
    <td>
      Control
    </td>
    <td>
      getGroupData
    </td>
    <td>
      Запрос данных о группах для формирования отчета
    </td>
  </tr>
  <tr>
    <td>
      Group
    </td>
    <td>
      Entity
    </td>
    <td>
      -
    </td>
    <td>
      Хранит данные о группах
    </td>
  </tr>
  <tr>
    <td>
      Report
    </td>
    <td>
      Entity
    </td>
    <td>
      -
    </td>
    <td>
      Хранит данные об отчетах
    </td>
  </tr>
</table>

Таблица 10 – спецификация сообщений

<table>
  <tr>
    <th>
      №
    </th>
    <th>
      Операция
    </th>
    <th>
      Возврат
    </th>
    <th>
      Параметры
    </th>
    <th>
      Тип
    </th>
    <th>
      Отправитель
    </th>
    <th>
      Получатель
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      1
    </td>
    <td>
      inputReportPeriod
    </td>
    <td>
      void
    </td>
    <td>
      period
    </td>
    <td>
      call
    </td>
    <td>
      Пользователь
    </td>
    <td>
      ReportView
    </td>
    <td>
      Ввод периода формирование отчета
    </td>
  </tr>
  <tr>
    <th>
      2
    </th>
    <th>
      generateReport
    </th>
    <th>
      void
    </th>
    <th>
      period, group
    </th>
    <th>
      call
    </th>
    <th>
      ReportView
    </th>
    <th>
      ReprotController
    </th>
    <th>
      Передает данные для генерации отчета
    </th>
  </tr>
  <tr>
    <td>
      3
    </td>
    <td>
      getGroupData
    </td>
    <td>
      groupData
    </td>
    <td>
      group
    </td>
    <td>
      call
    </td>
    <td>
      ReportController
    </td>
    <td>
      Group
    </td>
    <td>
      Возвращает данные группы для формирования отчета
    </td>
  </tr>
  <tr>
    <td>
      4
    </td>
    <td>
      Возврат
    </td>
    <td>
      groupData
    </td>
    <td>
      -
    </td>
    <td>
      return
    </td>
    <td>
      Group
    </td>
    <td>
      ReportController
    </td>
    <td>
      Возврат данных о группе
    </td>
  </tr>
  <tr>
    <td>
      5
    </td>
    <td>
      createReport
    </td>
    <td>
      Report| null
    </td>
    <td>
      groupData
    </td>
    <td>
      call
    </td>
    <td>
      ReportController
    </td>
    <td>
      Report
    </td>
    <td>
      Создание отчета и сохранение в системе
    </td>
  </tr>
  <tr>
    <td>
      6
    </td>
    <td>
      Возврат
    </td>
    <td>
      Report | null
    </td>
    <td>
      -
    </td>
    <td>
      return
    </td>
    <td>
      ReportController
    </td>
    <td>
      ReportView
    </td>
    <td>
      Возврат отчета пользователю
    </td>
  </tr>
</table>


## Просмотр информации о группе

Диаграмма последовательности сообщений процесса просмотра информации о группе показана на рисунке 35

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant AGV as AllGroupView(Boundary Object)
    participant GV as GroupView(Boundary Object)
    participant GC as GroupController(Control Object)
    participant G as Group(Entity Object)

    P->>AGV: showAllGroups
    AGV->>GC: getGroup(groupID)
    GC->>G: getGroupInfo(groupID)
    G-->>GC: groupInfo
    GC-->>GV: showGroupInfo(groupInfo)
```

Рисунок 8 – диаграмма последовательности сообщений процесса просмотра группы

<table>
  <tr>
    <th>
      <p>2</p>
    </th>
    <th>
      <p>generateReport</p>
    </th>
    <th>
      <p>void</p>
    </th>
    <th>
      <p>period, group</p>
    </th>
    <th>
      <p>call</p>
    </th>
    <th>
      <p>ReportView</p>
    </th>
    <th>
      <p>ReprotController</p>
    </th>
    <th>
      <p>Передает данные для генерации отчета</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>3</p>
    </td>
    <td>
      <p>getGroupData</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>group</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>ReportController</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>Возвращает данные группы для формирования отчета</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>4</p>
    </td>
    <td>
      <p>Возврат</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>return</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>ReportController</p>
    </td>
    <td>
      <p>Возврат данных о группе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>5</p>
    </td>
    <td>
      <p>createReport</p>
    </td>
    <td>
      <p>Report| null</p>
    </td>
    <td>
      <p>groupData</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>ReportController</p>
    </td>
    <td>
      <p>Report</p>
    </td>
    <td>
      <p>Создание отчета и сохранение в системе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>6</p>
    </td>
    <td>
      <p>Возврат</p>
    </td>
    <td>
      <p>Report | null</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>return</p>
    </td>
    <td>
      <p>ReportController</p>
    </td>
    <td>
      <p>ReportView</p>
    </td>
    <td>
      <p>Возврат отчета пользователю</p>
    </td>
  </tr>
</table>

процесса просмотра группы показаны в таблицах 34-35
Таблица 11 – спецификация объектов

<table>
  <tr>
    <th>
      Имя объекта
    </th>
    <th>
      Класс
    </th>
    <th>
      Инициируемые сообщения
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      Пользователь
    </td>
    <td>
      Актер
    </td>
    <td>
      showAllGroup
    </td>
    <td>
      Запрос на показ всех групп
    </td>
  </tr>
  <tr>
    <td>
      AllGroupView
    </td>
    <td>
      Boundary
    </td>
    <td>
      getGroup
    </td>
    <td>
      Отображение всех групп
    </td>
  </tr>
  <tr>
    <td>
      GroupView
    </td>
    <td>
      Boundary
    </td>
    <td>
      -
    </td>
    <td>
      Отображение конкретной группы
    </td>
  </tr>
  <tr>
    <td>
      GroupController
    </td>
    <td>
      Control
    </td>
    <td>
      getGroupInfo
    </td>
    <td>
      Запрос данных о выбранной группе
    </td>
  </tr>
</table>

Таблица 12 – спецификация сообщения

<table>
  <tr>
    <th>
      №
    </th>
    <th>
      Операция
    </th>
    <th>
      Возврат
    </th>
    <th>
      Параметры
    </th>
    <th>
      Тип
    </th>
    <th>
      Отправитель
    </th>
    <th>
      Получатель
    </th>
    <th>
      Описание
    </th>
  </tr>
  <tr>
    <td>
      1
    </td>
    <td>
      showAllGroup
    </td>
    <td>
      void
    </td>
    <td>
      -
    </td>
    <td>
      call
    </td>
    <td>
      Пользователь
    </td>
    <td>
      AllGroupView
    </td>
    <td>
      Отображение всех групп
    </td>
  </tr>
  <tr>
    <td>
      2
    </td>
    <td>
      getGroup
    </td>
    <td>
      void
    </td>
    <td>
      groupID
    </td>
    <td>
      call
    </td>
    <td>
      AllGroupView
    </td>
    <td>
      GroupController
    </td>
    <td>
      Получение информации о выбранной группе
    </td>
  </tr>
  <tr>
    <td>
      3
    </td>
    <td>
      getGroupInfo
    </td>
    <td>
      groupInfo
    </td>
    <td>
      groupID
    </td>
    <td>
      Call
    </td>
    <td>
      GroupController
    </td>
    <td>
      Group
    </td>
    <td>
      Запрос данных о группе
    </td>
  </tr>
  <tr>
    <td>
      4
    </td>
    <td>
      Возврат
    </td>
    <td>
      groupInfo
    </td>
    <td>
      -
    </td>
    <td>
      return
    </td>
    <td>
      Group
    </td>
    <td>
      GroupController
    </td>
    <td>
      Возврат данных о группе
    </td>
  </tr>
  <tr>
    <td>
      5
    </td>
    <td>
      showGroupInfo
    </td>
    <td>
      void
    </td>
    <td>
      groupInfo
    </td>
    <td>
      call
    </td>
    <td>
      GroupController
    </td>
    <td>
      GroupView
    </td>
    <td>
      Показ данных о группе
    </td>
  </tr>
</table>

<table>
  <tr>
    <th>
      <p>Имя объекта</p>
    </th>
    <th>
      <p>Класс</p>
    </th>
    <th>
      <p>Инициируемые сообщения</p>
    </th>
    <th>
      <p>Описание</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>Пользователь</p>
    </td>
    <td>
      <p>Актер</p>
    </td>
    <td>
      <p>showAllGroup</p>
    </td>
    <td>
      <p>Запрос на показ всех групп</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>AllGroupView</p>
    </td>
    <td>
      <p>Boundary</p>
    </td>
    <td>
      <p>getGroup</p>
    </td>
    <td>
      <p>Отображение всех групп</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>GroupView</p>
    </td>
    <td>
      <p>Boundary</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>Отображение конкретной группы</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Control</p>
    </td>
    <td>
      <p>getGroupInfo</p>
    </td>
    <td>
      <p>Запрос данных о выбранной группе</p>
    </td>
  </tr>
</table>




<table>
  <tr>
    <th>
      <p>№</p>
    </th>
    <th>
      <p>Операция</p>
    </th>
    <th>
      <p>Возврат</p>
    </th>
    <th>
      <p>Параметры</p>
    </th>
    <th>
      <p>Тип</p>
    </th>
    <th>
      <p>Отправитель</p>
    </th>
    <th>
      <p>Получатель</p>
    </th>
    <th>
      <p>Описание</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>1</p>
    </td>
    <td>
      <p>showAllGroup</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>Пользователь</p>
    </td>
    <td>
      <p>AllGroupView</p>
    </td>
    <td>
      <p>Отображение всех групп</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>2</p>
    </td>
    <td>
      <p>getGroup</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>groupID</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>AllGroupView</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Получение информации о выбранной группе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>3</p>
    </td>
    <td>
      <p>getGroupInfo</p>
    </td>
    <td>
      <p>groupInfo</p>
    </td>
    <td>
      <p>groupID</p>
    </td>
    <td>
      <p>Call</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>Запрос данных о группе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>4</p>
    </td>
    <td>
      <p>Возврат</p>
    </td>
    <td>
      <p>groupInfo</p>
    </td>
    <td>
      <p>-</p>
    </td>
    <td>
      <p>return</p>
    </td>
    <td>
      <p>Group</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>Возврат данных о группе</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>5</p>
    </td>
    <td>
      <p>showGroupInfo</p>
    </td>
    <td>
      <p>void</p>
    </td>
    <td>
      <p>groupInfo</p>
    </td>
    <td>
      <p>call</p>
    </td>
    <td>
      <p>GroupController</p>
    </td>
    <td>
      <p>GroupView</p>
    </td>
    <td>
      <p>Показ данных о группе</p>
    </td>
  </tr>
</table>

<table>
  <tr>
    <th>
      Имя состояния
    </th>
    <th>
      Тип
    </th>
    <th>
      Входы
    </th>
    <th>
      Выходы
    </th>
    <th>
      Описание
    </th>
  </tr>
</table>

# 1.3. Диаграмма состояний классов системы, спецификация состояний и переходов

Диаграмма состояний описывает жизненный цикл одного конкретного класса, фиксируя, какие состояния он может принимать, события, запускающие переходы между состояниями, и действия, выполняемые при входе/выходе из них.

## Авторизация пользователя

Диаграмма состояний класса AuthController показана на рисунке 36

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> CheckingCredentials: validate()
    CheckingCredentials --> Authenticated: success
    CheckingCredentials --> error: failure
    Authenticated --> idle: login()
    error --> idle: reset()
```

Рисунок 9 – диаграмма состояний класса AuthController

Спецификация диаграммы состояний показана в таблице 36

Таблица 13 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>validate</td>
        <td>Ожидание входа</td>
    </tr>
    <tr>
        <td>ChekcingCreden-<br/>tials</td>
        <td>Деятельность</td>
        <td>validate</td>
        <td>success/failure</td>
        <td>Проверка<br/>данных</td>
    </tr>
    <tr>
        <td>Authenticated</td>
        <td>Данные</td>
        <td>success</td>
        <td>login</td>
        <td>Пользователь<br/>авторизован</td>
    </tr>
    <tr>
        <td>Error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Неверные<br/>данные</td>
    </tr>
  </tbody>
</table>

<table>
  <tr>
    <th>
      <p>Имя состояния</p>
    </th>
    <th>
      <p>Тип</p>
    </th>
    <th>
      <p>Входы</p>
    </th>
    <th>
      <p>Выходы</p>
    </th>
    <th>
      <p>Описание</p>
    </th>
  </tr>
</table>

**Добавление группы**

Диаграмма состояний класса GroupController показана на рисунке 37

```mermaid
stateDiagram-v2
    idle --> gettingInfo : addGroup()
    gettingInfo --> savingGroup : getGroupInfo()
    savingGroup --> groupSaved : success
    savingGroup --> error : failure
    groupSaved --> idle : showGroup()
    error --> idle : showError()
```

Рисунок 10 – диаграмма состояний класса GroupController

Спецификация диаграммы состояний показана в таблице 37

Таблица 14 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>addGroup</td>
        <td>Ожидание<br/>данных группы</td>
    </tr>
    <tr>
        <td>gettingInfo</td>
        <td>Деятельность</td>
        <td>addGroup</td>
        <td>getGroupInfo</td>
        <td>Запрос данных<br/>группы</td>
    </tr>
    <tr>
        <td>savingGroup</td>
        <td>Деятельность</td>
        <td>gettingInfo</td>
        <td>success/failure</td>
        <td>Добавление<br/>группы</td>
    </tr>
    <tr>
        <td>groupSaved</td>
        <td>Данные</td>
        <td>success</td>
        <td>showGroup</td>
        <td>Показ<br/>сохраненной<br/>группы</td>
    </tr>
    <tr>
        <td>error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Отображение<br/>ошибки</td>
    </tr>
  </tbody>
</table>

**Формирование отчета**

Диаграмма состояний класса ReportController показана на рисунке 38

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> FetchingData : generateReport()
    FetchingData --> CreatingReport : getGroupData()
    CreatingReport --> reportCreated : success
    CreatingReport --> error : failure
    reportCreated --> idle : showReport()
    error --> idle : showError()
```

Рисунок 11 – диаграмма состояний класса ReportController

Спецификация диаграммы состояний показана в таблице 38

Таблица 15 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>generateReport</td>
        <td>Ожидание периода формирования отчета</td>
    </tr>
    <tr>
        <td>FetchingData</td>
        <td>Деятельность</td>
        <td>generateReport</td>
        <td>getGroupData</td>
        <td>Запрос данных для отчета</td>
    </tr>
    <tr>
        <td>CreatinngReport</td>
        <td>Деятельность</td>
        <td>getGroupData</td>
        <td>success/failure</td>
        <td>Создание отчета</td>
    </tr>
    <tr>
        <td>reportCreated</td>
        <td>Данные</td>
        <td>success</td>
        <td>showReport</td>
        <td>Показ созданного отчета</td>
    </tr>
    <tr>
        <td>error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Отображение ошибки</td>
    </tr>
  </tbody>
</table>

## Просмотр информации о группе

Диаграмма состояний класса GroupController показана на рисунке 39

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> FetchingGroupInfo : getGroupInfo()
    FetchingGroupInfo --> groupInfoRecieved : success
    FetchingGroupInfo --> error : failure
    groupInfoRecieved --> idle : showGroup()
    error --> idle : showError()
```

Рисунок 12 – диаграмма состояний класса GroupController

Спецификация диаграммы состояний показана в таблице 39

Таблица 16 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>generateReport</td>
        <td>Ожидание запроса на показ группы</td>
    </tr>
    <tr>
        <td>Fetching-<br/>GroupInfo</td>
        <td>Деятельность</td>
        <td>getGroupInfo</td>
        <td>success/failure</td>
        <td>Запрос данных группы для отображения</td>
    </tr>
    <tr>
        <td>groupInfoRe-<br/>cieved</td>
        <td>Данные</td>
        <td>success</td>
        <td>showGroup()</td>
        <td>Отображение найденной группы</td>
    </tr>
    <tr>
        <td>error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Отображение ошибки</td>
    </tr>
  </tbody>
</table>

## 1.4. Диаграмма активности

Диаграмма активности описывает алгоритм или поток управления внутри процесса

**Авторизация пользователя**

Диаграмма активности процесса авторизации пользователя показана на рисунке 40

```mermaid
graph TD

Start(( )) --> Input[Ввод логина и пароля]

Input --> Decision1{Пользователь найден?}

Decision1 -- Да --> Check[Проверка пароля]

Decision1 -- Нет --> ShowError1["Показать сообщение 'Пользователь не найден'"]

Check --> Decision2{Пароль верен?}

Decision2 -- Да --> ShowMain[Показать главную страницу]

Decision2 -- Нет --> ShowError2["Показать сообщение 'Неверный пароль'"]

ShowMain --> End(( ))

ShowError1 --> End

ShowError2 --> End

classDef processNode stroke:#818cf8,fill:#eef2ff

classDef decisionNode stroke:#fb923c,fill:#fff7ed

classDef errorNode stroke:#f87171,fill:#fef2f2

classDef successNode stroke:#4ade80,fill:#f0fdf4

class Input,CheckRights processNode

class Decision1,Decision2 decisionNode

class ShowError1,ShowError2 errorNode

class AddGroup successNode
```

Рисунок 13 – диаграмма активности процесса авторизации пользователя

Спецификация диаграммы активности показана в таблице 40

Таблица 17 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Ввод логина</td>
        <td>-</td>
        <td>Логин</td>
        <td>Ввод логина пользователя</td>
    </tr>
    <tr>
        <td>Проверка логина</td>
        <td>Логин</td>
        <td>Успех/ошибка</td>
        <td>Поиск логина по базе</td>
    </tr>
    <tr>
        <td>Показ сообщения «Пользователь не найден»</td>
        <td>Ошибка</td>
        <td>Сообщение об ошибке</td>
        <td>Сообщение об ошибке поиска пользователя</td>
    </tr>
    <tr>
        <td>Проверка пароля</td>
        <td>Пароль</td>
        <td>Успех/ошибка</td>
        <td>Сравнения хэша пароля с хэшем в базе</td>
    </tr>
    <tr>
        <td>Показ главной страницы</td>
        <td>Успех</td>
        <td>-</td>
        <td>Показ главной страницы после успешной авторизации</td>
    </tr>
    <tr>
        <td>Показ сообщения «Неверный пароль»</td>
        <td>Ошибка</td>
        <td>-</td>
        <td>Сообщение об ошибке пароля</td>
    </tr>
  </tbody>
</table>

## Добавление группы

Диаграмма активности процесса добавления группы в систему показана на рисунке 41

```mermaid
graph TD

Start(( )) --> Input[Ввод данных группы]

Input --> Decision1{Группа найдена?}

Decision1 -- Да --> CheckRights[Проверка прав пользователя]

Decision1 -- Нет --> ShowError1[Показать сообщение Группа не найдена]

CheckRights --> Decision2{Пользователь является модератором?}

Decision2 -- Да --> AddGroup[Добавить группу]

Decision2 -- Нет --> ShowError2[Показать сообщение Пользователь не является модератором]

AddGroup --> End(( ))

ShowError1 --> End

ShowError2 --> End

classDef processNode stroke:#818cf8,fill:#eef2ff

classDef decisionNode stroke:#fb923c,fill:#fff7ed

classDef errorNode stroke:#f87171,fill:#fef2f2

classDef successNode stroke:#4ade80,fill:#f0fdf4

class Input,CheckRights processNode

class Decision1,Decision2 decisionNode

class ShowError1,ShowError2 errorNode

class AddGroup successNode
```

Рисунок 14 – диаграмма активности процесса добавления группы

Спецификация диаграммы активности показана в таблице 41

Таблица 18 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Ввод данных</td>
        <td>-</td>
        <td>Данные группы</td>
        <td>Ввод данных группы</td>
    </tr>
    <tr>
        <td>Поиск группы</td>
        <td>Данные группы</td>
        <td>Успех/ошибка</td>
        <td>Поиск группы на платформе</td>
    </tr>
    <tr>
        <td>Показ сообщения «Группа не найдена»</td>
        <td>Ошибка</td>
        <td>Сообщение об ошибке</td>
        <td>Сообщение об ошибке поиска группы</td>
    </tr>
    <tr>
        <td>Проверка прав пользователя</td>
        <td>Данные группы,<br/>данные пользователя</td>
        <td>Успех/ошибка</td>
        <td>Проверка прав пользователя для доступа к группе</td>
    </tr>
    <tr>
        <td>Добавление группы</td>
        <td>Успех</td>
        <td>-</td>
        <td>Добавление группы в системе и вывод сообщения об успехе</td>
    </tr>
    <tr>
        <td>Показ сообщения «Пользователь не является модератором»</td>
        <td>Ошибка</td>
        <td>-</td>
        <td>Сообщение об ошибке проверки прав доступа</td>
    </tr>
  </tbody>
</table>

# Создание отчета

Диаграмма активности процесса формирования отчета показана на рисунке 42

```mermaid
graph TD
    Start(( )) --> Action1[Выбор периода]
    Action1 --> Action2[Запрос данных о группах]
    Action2 --> Action3[Формирование отчета]
    Action3 --> Action4[Сохранение отчета]
    Action4 --> End((( )))
```

Рисунок 15 – диаграмма активности процесса формирования отчета

Спецификация диаграммы активности показана в таблице 42

Таблица 19 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Выбор периода</td>
        <td>-</td>
        <td>Период формирования отчета</td>
        <td>Ввод периода для формирования отчета</td>
    </tr>
    <tr>
        <td>Запрос данных о группах</td>
        <td>Период, группы</td>
        <td>Данные групп</td>
        <td>Получение данных для формирования отчета</td>
    </tr>
    <tr>
        <td>Формирования отчета</td>
        <td>Данные групп</td>
        <td>Сформированный отчет</td>
        <td>Формирование отчета</td>
    </tr>
    <tr>
        <td>Сохранение отчета</td>
        <td>Сформированный отчет</td>
        <td>-</td>
        <td>Сохранение отчета в систему</td>
    </tr>
  </tbody>
</table>

## Просмотр информации о группе

Диаграмма активности процесса просмотра информации о группе показана на рисунке 43

```mermaid
graph TD
    Start(( )) --> Action1[Выбор группы]
    Action1 --> Action2[Запрос данных о группе]
    Action2 --> Action3[Отображение данных о группе]
    Action3 --> End(( ))
```

Рисунок 16 – диаграмма активности процесса просмотра информации о группе

Спецификация диаграммы активности показана в таблице 43

Таблица 20 – спецификация диаграммы активности

<table>
  <tr>
    <th>
      idle
    </th>
    <th>
      Готовность
    </th>
    <th>
      -
    </th>
    <th>
      validate
    </th>
    <th>
      Ожидание входа
    </th>
  </tr>
  <tr>
    <td>
      ChekcingCredentials
    </td>
    <td>
      Деятельность
    </td>
    <td>
      validate
    </td>
    <td>
      success/failure
    </td>
    <td>
      Проверка данных
    </td>
  </tr>
  <tr>
    <td>
      Authenticated
    </td>
    <td>
      Данные
    </td>
    <td>
      success
    </td>
    <td>
      login
    </td>
    <td>
      Пользователь авторизован
    </td>
  </tr>
  <tr>
    <td>
      Error
    </td>
    <td>
      Ошибка
    </td>
    <td>
      failure
    </td>
    <td>
      showError
    </td>
    <td>
      Неверные данные
    </td>
  </tr>
</table>

<table>
  <tr>
    <th>
      <p>idle</p>
    </th>
    <th>
      <p>Готовность</p>
    </th>
    <th>
      <p>-</p>
    </th>
    <th>
      <p>validate</p>
    </th>
    <th>
      <p>Ожидание входа</p>
    </th>
  </tr>
  <tr>
    <td>
      <p>ChekcingCredentials</p>
    </td>
    <td>
      <p>Деятельность</p>
    </td>
    <td>
      <p>validate</p>
    </td>
    <td>
      <p>success/failure</p>
    </td>
    <td>
      <p>Проверка данных</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Authenticated</p>
    </td>
    <td>
      <p>Данные</p>
    </td>
    <td>
      <p>success</p>
    </td>
    <td>
      <p>login</p>
    </td>
    <td>
      <p>Пользователь авторизован</p>
    </td>
  </tr>
  <tr>
    <td>
      <p>Error</p>
    </td>
    <td>
      <p>Ошибка</p>
    </td>
    <td>
      <p>failure</p>
    </td>
    <td>
      <p>showError</p>
    </td>
    <td>
      <p>Неверные данные</p>
    </td>
  </tr>
</table>