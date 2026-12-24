'use strict';
const TOKEN = location.hash.slice(1);
const QP = new URLSearchParams(location.search).get('page');
history.replaceState(null, '', location.pathname);

const T = {
ru: {
  naBlocked:'Недоступно', network:'Сеть', apps:'Приложения', grpOpt:'Оптимизация', grpCare:'Обслуживание', grpProof:'Проверка',
  ntSub:'Подключение, задержка до роутера и интернета, скорость DNS. Смена DNS записывается в журнал и отменяется одной кнопкой.',
  ntAdapters:'Сетевые адаптеры', ntActive:'используется', ntDown:'не подключён', ntWifi:'Wi‑Fi', ntWired:'Кабель', ntSpeed:'Скорость', ntGw:'Роутер', ntDNS:'DNS', ntDhcp:'от роутера (DHCP)', ntStatic:'задан вручную', ntMbps:'Мбит/с',
  ntPing:'Задержка', ntPingD:'20 пакетов к каждому узлу. Для игр важны не только средний пинг, но и джиттер (насколько он скачет) и потери.', ntRun:'Измерить', ntRunning:'Измеряю задержку…',
  ntTarget:'Узел', ntAvg:'Средний, мс', ntJit:'Джиттер, мс', ntLoss:'Потери', ntMinMax:'Мин / макс',
  ntHintRouter:'До роутера больше 3 мс: проблема внутри дома (Wi‑Fi, кабель или перегруженный роутер). Игровой сервер тут ни при чём.', ntHintJit:'Пинг скачет больше чем на 5 мс: в игре это ощущается как рывки. Частые причины: Wi‑Fi, загрузки в фоне, перегруженный канал.', ntHintLoss:'Есть потери пакетов: в игре это телепорты и «не засчитанные» выстрелы. Проверьте кабель и Wi‑Fi, затем звоните провайдеру.', ntHintOK:'Сеть в порядке: задержка ровная, потерь нет.',
  ntDNSb:'Скорость DNS', ntDNSbD:'DNS переводит имена сайтов в адреса. Влияет на скорость открытия сайтов и подключения лаунчеров, но не на пинг в самой игре.', ntBench:'Сравнить', ntBenching:'Сравниваю DNS-серверы…',
  ntMedian:'Медиана, мс', ntUse:'Использовать', ntCurrent:'текущий', ntAuto:'Вернуть DNS от роутера', ntFlush:'Очистить кэш DNS', ntFlushed:'Кэш DNS очищен', ntDnsSet:'DNS изменён', ntFail:'не ответил',
  ntTweaks:'Настройки сети', ntMyths:'Сетевые мифы', ntMythsD:'Популярные «сетевые твики», которые не меняют пинг в играх. Найденные на этом ПК можно вернуть к стандарту на странице «Старые твики».', ntOpen:'Сетевые параметры Windows', ntNoAdapter:'Активное подключение не найдено', ntRefresh:'Обновить',
  apSub:'Встроенные приложения Windows, которые можно удалить без вреда для системы. Показан только проверенный список: системные компоненты (Store, Фото, Калькулятор, Game Bar) в него не входят и не удаляются.',
  apRemove:'Удалить выбранные', apNone:'Лишних встроенных приложений не найдено', apConfirm:'Приложения удаляются для текущего пользователя. Любое можно вернуть из Microsoft Store: ссылка останется в журнале. Продолжить?', apRemoved:'Удалено приложений', apReinstall:'Открыть в Store', apLoading:'Читаю список приложений…', apRemoveV:'удалить',
  clAge:'Только файлы старше', clAgeDef:'по умолчанию', clAge7:'7 дней', clAge30:'30 дней', clFolders:'папок', clG_system:'Windows', clG_apps:'Программы и браузеры', clG_games:'Игры и видеокарта',
  hsManual:'отменяется переустановкой из Store',
  lab:'Данные тестов', lbSub:'Что реально меняет FPS в CS2: открытый набор замеров cs2kitchen, пересчитанный из сырых логов кадров. Проценты показывают изменение к предыдущему шагу на стенде автора. На другом железе цифры будут другими, поэтому каждый пункт помечен: применим ли он к этому ПК и что с ним можно сделать.',
  lbRig:'Стенд', lbMethod:'Как читать', lbMethodD:'Главные метрики: P1 и P0.1 (FPS в худшем 1% и 0,1% кадров), они отвечают за плавность. Средний FPS в этом наборе скачет на 14% при неизменном P1 и доказательством не считается. Разброс между прогонами около ±1%, поэтому всё, что меньше 2%, считается шумом. Шаги накопительные: каждый сравнивается с предыдущим.',
  lbTotal:'От чистой Windows до лучшей конфигурации', lbFake:'Как подделывают результаты', lbFakeD:'Выгнать ботов с карты теста или оставить открытой консоль: оба приёма завышают FPS. Требуйте полную запись прогона, а не скриншот.',
  lbAll:'Все', lbHere:'Для этого ПК', lbG_windows:'Windows и программы', lbG_hardware:'Железо', lbG_bios:'BIOS: любая платформа', lbG_amd:'BIOS: AMD AM5',
  v_gain:'есть прирост', v_none:'нет эффекта', v_harm:'вредит', v_mixed:'неоднозначно', lbNoData:'цифр нет', lbNA:'не для этого ПК',
  how_app:'в приложении', how_bios:'вручную в BIOS', how_manual:'вручную', lbOpen:'Открыть', lbSrc:'Исходные данные', lbVideo:'Видео автора', lbChange:'Изменение',
  c0Title:'Эксперимент: CS2 без ядра 0', c0Desc:'Игре запрещается первое физическое ядро, на котором Windows обслуживает прерывания и системные потоки. В открытом тесте cs2kitchen это дало +7…10% P1 на Ryzen 9800X3D. На другом процессоре эффект может быть нулевым или отрицательным, поэтому сначала замер.',
  c0Skips:'Логические процессоры, которые игра не использует', c0Left:'остаётся',
  c0Active:'Маска применена к запущенной игре.', c0Wait:'Маска применится, когда CS2 запустится.', c0Foreign:'У игры уже есть маска от другой программы (например, Process Lasso). VEXORA её не трогает.',
  c0How:'Как проверить: 5 прогонов одного и того же теста с выключенной опцией, 5 с включённой, загрузить логи в «Замеры» и сравнить серии. Оставляйте только при приросте P1 выше шума.',
  c0Scope:'Работает, пока VEXORA открыт: маска ставится при каждом запуске CS2 и исчезает с закрытием игры. Файлы игры и реестр не меняются. Для постоянной работы без VEXORA автор теста использует правило CPU affinity в Process Lasso.',
  bnSeries:'Сравнение серий', bnSeriesD:'Прогоны с одинаковым названием и номером в конце («core0 on 1», «core0 on 2») объединяются в серию. Итог выносится только при трёх и более прогонах в каждой серии и разнице выше шума.',
  bnFew:'мало прогонов', mP1:'P1', mP01:'P0.1', runsN:'Прогонов', bnVerdict:'Итог по P1',
  bnKeep:'Изменение даёт прирост: оставляйте.', bnDrop:'Изменение ухудшает результат: откатите.', bnSame:'Разница в пределах шума: изменение ничего не даёт.', bnMore:'Нужно минимум 3 прогона в каждой серии.',
  overview:'Обзор', tweaks:'Твики', legacy:'Старые твики', startup:'Автозагрузка', cleanup:'Очистка', cs2:'CS2', bench:'Замеры', history:'Журнал',
  admin:'Администратор', noadmin:'Без прав администратора', restartAdmin:'Перезапустить от имени администратора',
  noadminBanner:'Просмотр работает полностью. Чтобы применять системные изменения, нужны права администратора.',
  scanning:'Сканирую оборудование…', ovSub:'Что найдено на этом ПК и что с этим стоит сделать.',
  profile:'Профиль', p1:'Сбалансированный', p2:'Соревновательный', p3:'Максимум',
  p1d:'Только изменения с измеренным эффектом и без побочных последствий.',
  p2d:'Добавляет настройки питания и задержки с вероятным эффектом. Риск низкий.',
  p3d:'Добавляет отключение защиты ядра VBS: до 5–10% FPS ценой безопасности.',
  changesReady:'изменение готово|изменения готовы|изменений готово', nothingToDo:'Всё уже настроено', nothingToDoD:'Для этого профиля изменений нет.',
  review:'Просмотреть и применить', findings:'Что найдено', system:'Система',
  cpu:'Процессор', gpu:'Видеокарта', ram:'Память', display:'Монитор', os:'Windows', sysdrive:'Системный диск', free:'свободно', cores:'ядер', threads:'потоков',
  planTitle:'План изменений', planNote:'Каждое изменение записывается в журнал и отменяется одной кнопкой.', restorePoint:'Создать точку восстановления Windows перед применением',
  apply:'Применить', cancel:'Отмена', close:'Закрыть', applying:'Применяю…', creatingRP:'Создаю точку восстановления и применяю…',
  doneTitle:'Готово', applied:'Применено', failed:'Не удалось', alreadySet:'уже настроено', legacyShort:'отмена старых твиков',
  needReboot:'Часть изменений вступит в силу после перезагрузки.', needRelogin:'Часть изменений вступит в силу после выхода из системы и повторного входа.',
  rpCreated:'Точка восстановления создана{time}.', rpRecent:'Новая точка восстановления не создана: уже есть недавняя{time}. Windows создаёт не больше одной за 24 часа.', rpFailed:'Точка восстановления не создана: {reason}. Продолжаю без неё — откат через журнал VEXORA работает.', rpNoAdmin:'нет прав администратора', rpNoResult:'Windows не сообщила о новой точке (защита системы может быть выключена)', rpUnknown:'причина неизвестна',
  twSub:'Каждый твик помечен уровнем доказательств. Переключатель применяет его и отменяет.',
  all:'Все', gaming:'Игры', system_:'Система', power:'Питание', network:'Сеть', privacy:'Приватность', comfort:'Удобство', services:'Службы', security:'Безопасность',
  MEASURED:'Измерено', PLAUSIBLE:'Вероятно', PLACEBO:'Плацебо', HARMFUL:'Вредно',
  risk:'Риск', SAFE:'нет', LOW:'низкий', MODERATE:'средний', HIGH:'высокий', EXPERIMENTAL:'эксперимент',
  reboot:'нужна перезагрузка', relogin:'нужен повторный вход', manual:'только вручную', inProfile:'профиль',
  g_latency:'задержка', g_fps:'FPS', g_background:'фон', g_space:'место', g_privacy:'приватность', g_comfort:'удобство', g_stability:'стабильность',
  current:'Сейчас', target:'Будет', setOutside:'Уже настроено до VEXORA. Отменять нечего.', needAdminT:'Нужны права администратора',
  confirmRisk:'Подтвердите изменение', iUnderstand:'Понимаю, применить',
  lgSub:'Следы прошлых оптимизаторов и ручных правок, от которых нет пользы или есть вред. VEXORA возвращает их к стандартным значениям Windows.',
  lgFound:'Найдено на этом ПК', lgNone:'Старых твиков не найдено', lgNoneD:'Все проверенные параметры имеют стандартные значения.', lgClean:'Проверено и в порядке',
  restoreDefault:'Вернуть стандарт', restoreAll:'Вернуть всё', refused:'Что VEXORA не делает и почему', undo:'Отменить',
  stSub:'Отключение работает так же, как в диспетчере задач: запись остаётся, программа просто не стартует.',
  name:'Программа', advice:'Рекомендация', keep:'оставить', optional:'по желанию', disable:'отключить', enabled:'Включено', stEmpty:'Записей автозагрузки нет',
  clSub:'Только кэши и временные файлы, которые программы создают заново. Личные файлы не затрагиваются.',
  clScan:'Считаю размер…', clClean:'Очистить выбранное', clSelected:'Выбрано', clDone:'Освобождено', clRecycle:'Корзина будет очищена безвозвратно. Продолжить?', clNothing:'пусто', clRescan:'Пересчитать',
  csSub:'Настройки, которые влияют на задержку и плавность. Перед каждым изменением создаётся резервная копия файлов.',
  csNotFound:'CS2 не найдена', csNotFoundD:'Steam или игра не установлены на этом ПК.',
  csVideo:'Видео', csLaunch:'Параметры запуска', csCfg:'Автоконфиг', csDriver:'Драйвер NVIDIA: настройте вручную в профиле CS2',
  setting:'Параметр', csOK:'в порядке', csLaunchCur:'Сейчас', csLaunchNew:'После очистки', csLaunchOK:'Мусорных параметров нет.', csLaunchEmpty:'(пусто)',
  csCfgD:'VEXORA создаёт wintuner.cfg и добавляет строку «exec wintuner» в начало autoexec.cfg. Ваши настройки в autoexec.cfg остаются и имеют приоритет.',
  csCfgOn:'Установлен и актуален.', csApply:'Применить выбранное', csRestore:'Вернуть последнюю копию', csGameRun:'CS2 запущена. Закройте игру: она перезаписывает настройки при выходе.',
  csSteamRun:'Steam запущен. Чтобы изменить параметры запуска, закройте Steam.', csApplied:'Настройки CS2 применены', csRestored:'Файлы CS2 восстановлены из копии',
  remove:'убрать', note:'внимание', csNoVideo:'Файл настроек видео не найден. Запустите игру один раз.', backups:'Резервных копий',
  bnSub:'Сначала снимок, потом изменение, потом второй снимок. Сравнивайте только снимки, сделанные в одинаковых условиях: после перезагрузки, без запущенных программ.',
  bnTake:'Сделать снимок', bnLabel:'Название снимка', bnRunning:'Измеряю (около 10 секунд). Не трогайте мышь…', bnSnap:'Снимки системы', bnNone:'Снимков пока нет',
  bnFrames:'Логи кадров из игры', bnFramesD:'Запишите одинаковый отрезок игры в CapFrameX или PresentMon до и после изменений и загрузите файлы захвата: JSON от CapFrameX или CSV. Можно выбрать сразу несколько.', bnImport:'Загрузить логи',
  m_timer:'Разрешение таймера, мс', m_sleep:'Sleep(1) без своего запроса таймера: медиана / p99, мс', m_cpu:'Тест одного ядра, мс', m_mem:'Копирование памяти, ГБ/с', m_busy:'Загрузка CPU в простое, %',
  m_dpc:'Время в DPC + прерываниях, %', m_procs:'Процессов', m_ram:'Занято памяти, МБ', m_boot:'Последняя загрузка, с', m_tw:'Твиков активно',
  metric:'Показатель', delta:'Разница', noise:'в пределах шума', better:'лучше', worse:'хуже', frames:'Кадров', avg:'Средний FPS', low1:'1% low', low01:'0.1% low', p99:'p99, мс', del:'Удалить',
  hsSub:'Все изменения, сделанные VEXORA. Любое можно отменить.', hsPartial:'частично: откат при сбое не удался', hsBroken:'Журнал изменений повреждён — откат прежних изменений отсюда недоступен:', hsEmpty:'Изменений пока не было', revertAll:'Отменить всё', reverted:'отменено', openData:'Папка данных', sysRestore:'Восстановление системы',
  revertedN:'Отменено записей', changes:'изменение|изменения|изменений', err:'Ошибка',
},
en: {
  naBlocked:'Not available', network:'Network', apps:'Apps', grpOpt:'Optimize', grpCare:'Maintain', grpProof:'Verify',
  ntSub:'Connection, latency to the router and the internet, DNS speed. DNS changes are journaled and undone with one button.',
  ntAdapters:'Network adapters', ntActive:'in use', ntDown:'not connected', ntWifi:'Wi‑Fi', ntWired:'Cable', ntSpeed:'Speed', ntGw:'Router', ntDNS:'DNS', ntDhcp:'from the router (DHCP)', ntStatic:'set by hand', ntMbps:'Mbit/s',
  ntPing:'Latency', ntPingD:'20 packets to each host. For games what matters is not only average ping but also jitter (how much it jumps) and loss.', ntRun:'Measure', ntRunning:'Measuring latency…',
  ntTarget:'Host', ntAvg:'Average, ms', ntJit:'Jitter, ms', ntLoss:'Loss', ntMinMax:'Min / max',
  ntHintRouter:'Over 3 ms to the router: the problem is inside the home (Wi‑Fi, cable or an overloaded router). The game server has nothing to do with it.', ntHintJit:'Ping jumps by more than 5 ms: in a game this feels like stutter. Common causes: Wi‑Fi, background downloads, a saturated line.', ntHintLoss:'Packets are lost: in a game that means teleports and shots that do not register. Check the cable and Wi‑Fi, then call your provider.', ntHintOK:'The network is fine: latency is steady and nothing is lost.',
  ntDNSb:'DNS speed', ntDNSbD:'DNS turns site names into addresses. It affects how fast sites open and launchers connect, not in-game ping.', ntBench:'Compare', ntBenching:'Comparing DNS servers…',
  ntMedian:'Median, ms', ntUse:'Use', ntCurrent:'current', ntAuto:'Back to router DNS', ntFlush:'Flush DNS cache', ntFlushed:'DNS cache flushed', ntDnsSet:'DNS changed', ntFail:'no reply',
  ntTweaks:'Network settings', ntMyths:'Network myths', ntMythsD:'Popular "network tweaks" that do not change in-game ping. Any found on this PC can be returned to defaults on the Legacy tweaks page.', ntOpen:'Windows network settings', ntNoAdapter:'No active connection found', ntRefresh:'Refresh',
  apSub:'Built-in Windows apps that can be removed without harming the system. Only a vetted list is shown: system components (Store, Photos, Calculator, Game Bar) are not on it and are never removed.',
  apRemove:'Remove selected', apNone:'No unwanted built-in apps found', apConfirm:'Apps are removed for the current user. Any of them can be reinstalled from Microsoft Store: the link stays in the journal. Continue?', apRemoved:'Apps removed', apReinstall:'Open in Store', apLoading:'Reading the app list…', apRemoveV:'remove',
  clAge:'Only files older than', clAgeDef:'default', clAge7:'7 days', clAge30:'30 days', clFolders:'folders', clG_system:'Windows', clG_apps:'Apps and browsers', clG_games:'Games and graphics',
  hsManual:'undone by reinstalling from the Store',
  lab:'Test data', lbSub:'What actually moves CS2 FPS: the open cs2kitchen data set, recomputed from the raw frame logs. Percentages are the change against the previous step on the author\'s rig. Other hardware will give other numbers, so every item says whether it applies to this PC and what can be done about it.',
  lbRig:'Rig', lbMethod:'How to read this', lbMethodD:'The main metrics are P1 and P0.1 (FPS in the worst 1% and 0.1% of frames); they decide smoothness. Average FPS in this data set swings by 14% with P1 unchanged and is not treated as proof. Run-to-run spread is about ±1%, so anything under 2% counts as noise. The steps are cumulative: each is compared with the previous one.',
  lbTotal:'From clean Windows to the best configuration', lbFake:'How results get faked', lbFakeD:'Kicking the bots from the benchmark map or leaving the console open: both inflate FPS. Ask for a full recording of the run, not a screenshot.',
  lbAll:'All', lbHere:'For this PC', lbG_windows:'Windows and software', lbG_hardware:'Hardware', lbG_bios:'BIOS: any platform', lbG_amd:'BIOS: AMD AM5',
  v_gain:'gain', v_none:'no effect', v_harm:'harmful', v_mixed:'mixed', lbNoData:'no numbers', lbNA:'not for this PC',
  how_app:'in the app', how_bios:'by hand in the BIOS', how_manual:'by hand', lbOpen:'Open', lbSrc:'Source data', lbVideo:'Author\'s video', lbChange:'Change',
  c0Title:'Experiment: CS2 off core 0', c0Desc:'The game is kept off the first physical core, where Windows services interrupts and system threads. In the open cs2kitchen test this gave +7…10% P1 on a Ryzen 9800X3D. On another CPU the effect can be zero or negative, so measure first.',
  c0Skips:'Logical processors the game does not use', c0Left:'left',
  c0Active:'The mask is applied to the running game.', c0Wait:'The mask will be applied when CS2 starts.', c0Foreign:'The game already has a mask set by another program (Process Lasso, for example). VEXORA leaves it alone.',
  c0How:'How to check: 5 runs of the same test with the option off, 5 with it on, load the logs into Measurements and compare the series. Keep it only if P1 gains more than noise.',
  c0Scope:'Works while VEXORA is open: the mask is set on every CS2 start and disappears when the game closes. Game files and the registry are not changed. For permanent use without VEXORA, the test\'s author uses a CPU affinity rule in Process Lasso.',
  bnSeries:'Series comparison', bnSeriesD:'Runs with the same name and a number at the end ("core0 on 1", "core0 on 2") form a series. A verdict is given only with three or more runs per series and a difference above noise.',
  bnFew:'too few runs', mP1:'P1', mP01:'P0.1', runsN:'Runs', bnVerdict:'Verdict on P1',
  bnKeep:'The change gives a gain: keep it.', bnDrop:'The change makes things worse: revert it.', bnSame:'The difference is within noise: the change does nothing.', bnMore:'At least 3 runs per series are needed.',
  overview:'Overview', tweaks:'Tweaks', legacy:'Legacy tweaks', startup:'Startup', cleanup:'Cleanup', cs2:'CS2', bench:'Measurements', history:'Journal',
  admin:'Administrator', noadmin:'No administrator rights', restartAdmin:'Restart as administrator',
  noadminBanner:'Everything can be viewed. Applying system changes needs administrator rights.',
  scanning:'Scanning hardware…', ovSub:'What was found on this PC and what is worth doing about it.',
  profile:'Profile', p1:'Balanced', p2:'Competitive', p3:'Maximum',
  p1d:'Only changes with a measured effect and no side effects.',
  p2d:'Adds power and latency settings with a plausible effect. Low risk.',
  p3d:'Adds disabling VBS kernel protection: up to 5–10% FPS at the cost of security.',
  changesReady:'change ready|changes ready', nothingToDo:'Everything is already set', nothingToDoD:'There are no changes for this profile.',
  review:'Review and apply', findings:'Findings', system:'System',
  cpu:'Processor', gpu:'Graphics', ram:'Memory', display:'Monitor', os:'Windows', sysdrive:'System drive', free:'free', cores:'cores', threads:'threads',
  planTitle:'Change plan', planNote:'Every change is journaled and can be undone with one button.', restorePoint:'Create a Windows restore point before applying',
  apply:'Apply', cancel:'Cancel', close:'Close', applying:'Applying…', creatingRP:'Creating a restore point and applying…',
  doneTitle:'Done', applied:'Applied', failed:'Failed', alreadySet:'already set', legacyShort:'legacy reverts',
  needReboot:'Some changes take effect after a restart.', needRelogin:'Some changes take effect after signing out and back in.',
  rpCreated:'Restore point created{time}.', rpRecent:'No new restore point: a recent one already exists{time}. Windows creates at most one per 24 hours.', rpFailed:'Restore point not created: {reason}. Continuing without it — rollback via the VEXORA journal still works.', rpNoAdmin:'no administrator rights', rpNoResult:'Windows reported no new point (System Protection may be off)', rpUnknown:'unknown reason',
  twSub:'Every tweak carries an evidence level. The switch applies it and undoes it.',
  all:'All', gaming:'Gaming', system_:'System', power:'Power', network:'Network', privacy:'Privacy', comfort:'Comfort', services:'Services', security:'Security',
  MEASURED:'Measured', PLAUSIBLE:'Plausible', PLACEBO:'Placebo', HARMFUL:'Harmful',
  risk:'Risk', SAFE:'none', LOW:'low', MODERATE:'moderate', HIGH:'high', EXPERIMENTAL:'experimental',
  reboot:'restart needed', relogin:'sign-out needed', manual:'manual only', inProfile:'profile',
  g_latency:'latency', g_fps:'FPS', g_background:'background', g_space:'disk space', g_privacy:'privacy', g_comfort:'comfort', g_stability:'stability',
  current:'Now', target:'Target', setOutside:'Already set before VEXORA. Nothing to undo.', needAdminT:'Administrator rights required',
  confirmRisk:'Confirm the change', iUnderstand:'I understand, apply',
  lgSub:'Traces of earlier optimizers and manual edits that bring no benefit or do harm. VEXORA returns them to Windows defaults.',
  lgFound:'Found on this PC', lgNone:'No legacy tweaks found', lgNoneD:'Every checked setting has its default value.', lgClean:'Checked and fine',
  restoreDefault:'Restore default', restoreAll:'Restore all', refused:'What VEXORA does not do, and why', undo:'Undo',
  stSub:'Disabling works the same way as in Task Manager: the entry stays, the program just does not start.',
  name:'Program', advice:'Advice', keep:'keep', optional:'optional', disable:'disable', enabled:'Enabled', stEmpty:'No startup entries',
  clSub:'Only caches and temporary files that programs recreate. Personal files are not touched.',
  clScan:'Measuring…', clClean:'Clean selected', clSelected:'Selected', clDone:'Freed', clRecycle:'The Recycle Bin will be emptied permanently. Continue?', clNothing:'empty', clRescan:'Rescan',
  csSub:'Settings that affect latency and smoothness. A backup of the files is made before every change.',
  csNotFound:'CS2 not found', csNotFoundD:'Steam or the game is not installed on this PC.',
  csVideo:'Video', csLaunch:'Launch options', csCfg:'Managed config', csDriver:'NVIDIA driver: set by hand in the CS2 profile',
  setting:'Setting', csOK:'fine', csLaunchCur:'Now', csLaunchNew:'After cleanup', csLaunchOK:'No dead options.', csLaunchEmpty:'(empty)',
  csCfgD:'VEXORA creates wintuner.cfg and adds an "exec wintuner" line at the top of autoexec.cfg. Your own autoexec.cfg settings stay and take priority.',
  csCfgOn:'Installed and current.', csApply:'Apply selected', csRestore:'Restore last backup', csGameRun:'CS2 is running. Close the game: it overwrites settings on exit.',
  csSteamRun:'Steam is running. Close Steam to change launch options.', csApplied:'CS2 settings applied', csRestored:'CS2 files restored from backup',
  remove:'remove', note:'note', csNoVideo:'Video settings file not found. Start the game once.', backups:'Backups',
  bnSub:'Snapshot first, then a change, then a second snapshot. Compare only snapshots taken under the same conditions: after a restart, with no programs running.',
  bnTake:'Take snapshot', bnLabel:'Snapshot name', bnRunning:'Measuring (about 10 seconds). Do not touch the mouse…', bnSnap:'System snapshots', bnNone:'No snapshots yet',
  bnFrames:'Frame logs from the game', bnFramesD:'Record the same stretch of gameplay in CapFrameX or PresentMon before and after changes and load the capture files: CapFrameX JSON or CSV. Several can be picked at once.', bnImport:'Load logs',
  m_timer:'Timer resolution, ms', m_sleep:'Sleep(1) without its own timer request: median / p99, ms', m_cpu:'Single-core test, ms', m_mem:'Memory copy, GB/s', m_busy:'Idle CPU load, %',
  m_dpc:'Time in DPCs + interrupts, %', m_procs:'Processes', m_ram:'Memory in use, MB', m_boot:'Last boot, s', m_tw:'Tweaks active',
  metric:'Metric', delta:'Difference', noise:'within noise', better:'better', worse:'worse', frames:'Frames', avg:'Average FPS', low1:'1% low', low01:'0.1% low', p99:'p99, ms', del:'Delete',
  hsSub:'Every change made by VEXORA. Any of them can be undone.', hsPartial:'partial: rollback after a failure did not complete', hsBroken:'The change journal is damaged — earlier changes cannot be undone from here:', hsEmpty:'No changes yet', revertAll:'Undo everything', reverted:'undone', openData:'Data folder', sysRestore:'System Restore',
  revertedN:'Entries undone', changes:'change|changes', err:'Error',
}};

const S = { net:null, ping:null, dnsb:null, apps:null, appSel:{}, clAge:0, clSkip:{}, page:'overview', st:null, open:{}, cat:'all', profile:2, startup:null, clean:null, sel:{}, cs2:null, lab:null, labAll:false, sA:null, sB:null, cmp:null, cs:{video:true,launch:true,autoexec:true}, bench:null, A:null, B:null, lang:'ru' };
const $ = id => document.getElementById(id);
const t = k => (T[S.lang][k] !== undefined ? T[S.lang][k] : k);
const L = o => o ? (o[S.lang] || o.en || '') : '';
// tn: word form for a number. Forms are split by '|': ru one|few|many, en one|other.
const tn = (k, n) => { const f = t(k).split('|'), a = n % 10, b = n % 100;
  return S.lang === 'ru' ? f[a === 1 && b !== 11 ? 0 : a >= 2 && a <= 4 && (b < 12 || b > 14) ? 1 : 2] : f[n === 1 ? 0 : 1]; };
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
// dec: decimal comma in the Russian UI.
const dec = v => S.lang === 'ru' ? String(v).replace(/(\d)\.(\d)/g, '$1,$2') : String(v);
const fmtB = b => b >= 1073741824 ? dec((b/1073741824).toFixed(2))+' GB' : b >= 1048576 ? (b/1048576).toFixed(0)+' MB' : b > 0 ? Math.max(1,Math.round(b/1024))+' KB' : '0';
const fmtT = s => { const d = new Date(s); return isNaN(d) ? '' : d.toLocaleString(S.lang === 'ru' ? 'ru-RU' : 'en-GB', {day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit'}); };

async function api(path, body) {
  const r = await fetch('/api/' + path, { method:'POST', headers:{'X-WT':TOKEN,'Content-Type':'application/json'}, body: JSON.stringify(body || {}) });
  const j = await r.json().catch(() => ({ error:'HTTP ' + r.status }));
  if (!r.ok) throw new Error(j.error || ('HTTP ' + r.status));
  return j;
}
function toast(msg, err) {
  const d = document.createElement('div'); d.className = 'toast' + (err ? ' err' : ''); d.textContent = msg;
  $('toast').appendChild(d); setTimeout(() => d.remove(), err ? 7000 : 3500);
}
function busy(txt) { $('busytxt').textContent = txt || ''; $('busy').classList.toggle('show', !!txt); }
async function guard(fn, txt) { try { if (txt) busy(txt); return await fn(); } catch (e) { toast(t('err') + ': ' + e.message, true); } finally { if (txt) busy(''); } }
function modal(html) { $('dlg').innerHTML = html; $('modal').classList.add('show'); }
function closeModal() { $('modal').classList.remove('show'); }

async function refresh() { S.st = await api('state'); render(); if (!S.st.infoReady) setTimeout(() => refresh().catch(() => {}), 700); }

const APP = () => (S.st && S.st.name) || 'VEXORA';
const ICON = {
  overview:'M3 12l9-8 9 8M5 10v10h14V10', tweaks:'M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0M14 4v4M8 10v4M16 16v4',
  network:'M2 9a15 15 0 0 1 20 0M5 12.5a10 10 0 0 1 14 0M8.5 16a5 5 0 0 1 7 0M12 19.5h0', cs2:'M12 3v4M12 17v4M3 12h4M17 12h4M12 8a4 4 0 1 0 0 8a4 4 0 1 0 0-8',
  cleanup:'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13', startup:'M12 3v9M6.3 7.3a8 8 0 1 0 11.4 0', apps:'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z',
  legacy:'M3 12a9 9 0 1 0 3-6.7M3 4v5h5', lab:'M9 3h6M10 3v6l-5 9a2 2 0 0 0 2 3h10a2 2 0 0 0 2-3l-5-9V3', bench:'M4 20V10M10 20V4M16 20v-7M22 20H2', history:'M12 7v5l3 3M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18',
};
const ico = k => `<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${ICON[k] || ''}"/></svg>`;

// ───── shared pieces ─────
function chips(v) {
  let h = `<span class="chip ${v.evidence}">${t(v.evidence)}</span>`;
  if (!v.myth) h += `<span class="chip">${t('g_' + v.goal)}</span>`;
  if (v.risk !== 'SAFE') h += `<span class="chip ${v.risk}">${t('risk')}: ${t(v.risk)}</span>`;
  if (v.reboot) h += `<span class="chip">${t(v.reboot)}</span>`;
  if (!v.myth) h += `<span class="chip">${v.tier ? t('inProfile') + ': ' + t('p' + v.tier) : t('manual')}</span>`;
  return h;
}
function details(v) {
  return `<div class="more"><p>${esc(L(v.why))}</p><table class="kv"><tr><td></td><td>${t('current')}</td><td>${t('target')}</td></tr>` +
    v.details.map(d => `<tr><td>${esc(d.label)}</td><td class="${d.ok ? 'yes' : 'no'}">${esc(d.current || '—')}</td><td>${esc(d.desired || '—')}</td></tr>`).join('') + '</table></div>';
}
function tweakRow(v) {
  let ctl = '';
  const naLong = v.status === 'na' && L(v.na).length > 48; // long reasons go under the description, not into the chip
  if (v.status === 'na') ctl = `<span class="chip" style="white-space:nowrap">${esc(naLong ? t('naBlocked') : L(v.na))}</span>`;
  else {
    const on = v.status === 'on';
    ctl = on && !v.entryId ? `<span class="chip MEASURED" title="${esc(t('setOutside'))}">${t('alreadySet')}</span>`
      : `<button class="sw ${on ? 'on' : v.status === 'partial' ? 'part' : ''}" data-a="toggle" data-id="${v.id}"></button>`;
  }
  return `<div class="row click" data-a="open" data-id="${v.id}"><div class="g"><div class="t">${esc(L(v.title))}</div><div class="d">${esc(L(v.desc))}</div>${naLong ? `<div class="d" style="color:var(--warn)">${esc(L(v.na))}</div>` : ''}<div class="chips">${chips(v)}</div></div>${ctl}</div>` +
    (S.open[v.id] ? details(v) : '');
}
const byId = id => S.st.tweaks.find(x => x.id === id);

// ───── pages ─────
const P = {};
P.overview = () => {
  const st = S.st, i = st.info, plan = st.plans[S.profile];
  let h = `<h1>${t('overview')}</h1><p class="sub">${t('ovSub')}</p>`;
  if (!st.admin) h += `<div class="banner"><div class="g">${t('noadminBanner')}</div><button class="btn" data-a="elevate">${t('restartAdmin')}</button></div>`;
  const ev = { MEASURED:0, PLAUSIBLE:0, legacy:0 };
  plan.forEach(id => { const v = byId(id); if (v.myth) ev.legacy++; else ev[v.evidence]++; });
  const parts = [];
  if (ev.MEASURED) parts.push(ev.MEASURED + ' ' + t('MEASURED').toLowerCase());
  if (ev.PLAUSIBLE) parts.push(ev.PLAUSIBLE + ' ' + t('PLAUSIBLE').toLowerCase());
  if (ev.legacy) parts.push(ev.legacy + ' ' + t('legacyShort'));
  h += `<div class="card hero"><div class="g"><div class="seg" style="margin-bottom:12px">` +
    [1,2,3].map(p => `<button data-a="profile" data-p="${p}" class="${S.profile === p ? 'on' : ''}">${t('p' + p)}</button>`).join('') + `</div>` +
    (plan.length ? `<div class="n">${plan.length} <span style="font-size:16px;font-weight:500;color:var(--mute)">${tn('changesReady', plan.length)}</span></div><div class="mute">${parts.join(' · ')}</div>`
                 : `<div class="n" style="font-size:22px">${t('nothingToDo')}</div><div class="mute">${t('nothingToDoD')}</div>`) +
    `<div class="mute small" style="margin-top:8px">${t('p' + S.profile + 'd')}</div></div>` +
    `<button class="btn pri" data-a="plan" ${plan.length ? '' : 'disabled'}>${t('review')}</button></div>`;
  h += `<h2>${t('findings')}</h2><div class="card">`;
  if (!st.infoReady) h += `<div class="empty">${t('scanning')}</div>`;
  else h += (st.findings || []).map(f => `<div class="find ${f.go ? 'row click' : ''}" ${f.go ? `data-a="go" data-to="${f.go}"` : ''}><span class="dot ${f.level}"></span><div><div class="t" style="font-weight:600">${esc(L(f.title))}</div><div class="d mute" style="font-size:13px">${esc(L(f.text))}</div></div></div>`).join('');
  h += '</div>';
  if (st.infoReady && i.cpu) {
    const g = (i.gpus || [])[0] || {}, vol = (i.volumes || []).find(v => /^c/i.test(v.letter)) || (i.volumes || [])[0];
    const sp = (i.sticks || [])[0] || {};
    const stat = (k, v, s) => `<div class="card stat"><small>${t(k)}</small><div title="${esc(v)}">${esc(v)}</div><span>${esc(s || '')}</span></div>`;
    h += `<h2>${t('system')}</h2><div class="grid">` +
      stat('cpu', i.cpu.replace(/\(R\)|\(TM\)|12th Gen |13th Gen |14th Gen /g, ''), `${i.cores} ${t('cores')} · ${i.threads} ${t('threads')}`) +
      stat('gpu', (g.name || '—').replace('NVIDIA GeForce ', ''), (g.vramMB ? Math.round(g.vramMB / 1024) + ' GB · ' : '') + (g.driverDate || '')) +
      stat('ram', Math.round(i.ramGB) + ' GB', `${(i.sticks || []).length} × ${Math.round(sp.capGB || 0)} GB · ${sp.configured || sp.speed || '?'} MHz`) +
      stat('display', `${i.display.w}×${i.display.h} · ${i.display.hz} Hz`, i.display.maxHz > i.display.hz ? 'max ' + i.display.maxHz + ' Hz' : '') +
      stat('os', i.os || 'Windows', i.build) +
      (vol ? stat('sysdrive', `${vol.freeGB.toFixed(0)} GB ${t('free')}`, `${vol.letter} ${vol.sizeGB.toFixed(0)} GB · ${vol.media || ''}`) : '') + '</div>';
  }
  return h;
};

P.tweaks = () => {
  const cats = ['all','gaming','power','system','network','privacy','comfort','services','security'];
  const list = S.st.tweaks.filter(v => !v.myth && (S.cat === 'all' || v.cat === S.cat));
  return `<h1>${t('tweaks')}</h1><p class="sub">${t('twSub')}</p><div class="tabs">` +
    cats.map(c => `<button class="tab ${S.cat === c ? 'on' : ''}" data-a="cat" data-c="${c}">${t(c === 'system' ? 'system_' : c)}</button>`).join('') +
    `</div><div class="card">${list.map(tweakRow).join('')}</div>`;
};

P.legacy = () => {
  const myths = S.st.tweaks.filter(v => v.myth), found = myths.filter(v => v.status === 'off' || v.status === 'partial'), clean = myths.filter(v => v.status === 'on');
  let h = `<h1>${t('legacy')}</h1><p class="sub">${t('lgSub')}</p>`;
  if (found.length) {
    h += `<div style="display:flex;align-items:center;justify-content:space-between"><h2 style="margin-top:8px">${t('lgFound')}</h2><button class="btn sm" data-a="legacyAll">${t('restoreAll')}</button></div><div class="card">` +
      found.map(v => `<div class="row click" data-a="open" data-id="${v.id}"><div class="g"><div class="t">${esc(L(v.title))}</div><div class="d">${esc(L(v.why))}</div><div class="chips">${chips(v)}</div></div><button class="btn sm" data-a="applyOne" data-id="${v.id}">${t('restoreDefault')}</button></div>` + (S.open[v.id] ? details(v) : '')).join('') + '</div>';
  } else h += `<div class="card empty"><b>${t('lgNone')}</b><br>${t('lgNoneD')}</div>`;
  if (clean.length) h += `<h2>${t('lgClean')}</h2><div class="card">` + clean.map(v => `<div class="row"><span class="dot good"></span><div class="g"><div>${esc(L(v.short) || L(v.title))}</div></div>${v.entryId ? `<button class="btn sm" data-a="revert" data-e="${v.entryId}">${t('undo')}</button>` : ''}</div>`).join('') + '</div>';
  h += `<h2>${t('refused')}</h2><div class="card">` + S.st.refused.map(a => `<div class="row"><div class="g"><div class="t">${esc(L(a.title))}</div><div class="d">${esc(L(a.why))}</div></div><span class="chip ${a.evidence}">${t(a.evidence)}</span></div>`).join('') + '</div>';
  return h;
};

P.startup = () => {
  let h = `<h1>${t('startup')}</h1><p class="sub">${t('stSub')}</p>`;
  if (!S.startup) { load('startup', 'startup'); return h + `<div class="card empty">…</div>`; }
  if (!S.startup.length) return h + `<div class="card empty">${t('stEmpty')}</div>`;
  const cls = { keep:'MEASURED', disable:'PLAUSIBLE', optional:'' };
  return h + `<div class="card"><table class="t"><tr><th>${t('name')}</th><th>${t('advice')}</th><th class="num">${t('enabled')}</th></tr>` +
    S.startup.map((it, n) => `<tr><td><div style="font-weight:600">${esc(it.name)}</div><div class="mono">${esc(it.command)}</div></td>` +
      `<td><span class="chip ${cls[it.advice]}">${t(it.advice)}</span><div class="small mute" style="margin-top:4px;max-width:260px">${esc(L(it.note))}</div></td>` +
      `<td class="num"><button class="sw ${it.enabled ? 'on' : ''}" data-a="stToggle" data-n="${n}" ${it.admin && !S.st.admin ? 'disabled title="' + esc(t('needAdminT')) + '"' : ''}></button></td></tr>`).join('') + '</table></div>';
};

P.cleanup = () => {
  let h = `<h1>${t('cleanup')}</h1><p class="sub">${t('clSub')}</p>`;
  h += `<div style="display:flex;align-items:center;gap:10px;margin:-6px 0 14px"><span class="mute small">${t('clAge')}</span><div class="seg">` +
    [[0,'clAgeDef'],[7,'clAge7'],[30,'clAge30']].map(([d,k]) => `<button data-a="clAge" data-d="${d}" class="${S.clAge === d ? 'on' : ''}">${t(k)}</button>`).join('') + '</div></div>';
  if (!S.clean) { load('clean', 'cleanup/scan', t('clScan'), items => items.forEach(it => { if (S.sel[it.id] === undefined) S.sel[it.id] = it.default && it.bytes > 0 && (!it.admin || S.st.admin); }), { minAgeDays: S.clAge }); return h; }
  let total = 0;
  const partBytes = it => (it.parts || []).filter(p => !S.clSkip[p.path]).reduce((a, p) => a + p.bytes, 0) + (it.kind === 'recycle' || !(it.parts || []).length ? it.bytes : 0);
  ['system','apps','games'].forEach(g => {
    const items = S.clean.filter(it => (it.group || 'system') === g);
    if (!items.length) return;
    h += `<h2>${t('clG_' + g)}</h2><div class="card">` + items.map(it => {
      const dis = it.bytes <= 0 || (it.admin && !S.st.admin), b = (it.parts || []).length ? partBytes(it) : it.bytes, open = S.open['c' + it.id];
      if (S.sel[it.id] && !dis) total += b;
      const n = (it.parts || []).length;
      return `<label class="row"><input type="checkbox" class="ck" data-c="clSel" data-id="${it.id}" ${S.sel[it.id] && !dis ? 'checked' : ''} ${dis ? 'disabled' : ''}>` +
        `<div class="g"><div class="t">${esc(L(it.title))}</div><div class="d">${esc(L(it.desc))}${it.admin && !S.st.admin ? ' · ' + t('needAdminT') : ''}</div>` +
        (n > 1 ? `<div class="chips"><span class="chip link" data-a="open" data-id="c${it.id}">${n} ${t('clFolders')} ${open ? '▴' : '▾'}</span></div>` : '') + `</div>` +
        `<div class="num" style="min-width:90px;text-align:right;font-weight:600">${it.bytes > 0 ? fmtB(b) : `<span class="mute" style="font-weight:400">${t('clNothing')}</span>`}</div></label>` +
        (open && n > 1 ? `<div class="more">` + it.parts.map(p => `<label style="display:flex;gap:10px;align-items:center;padding:3px 0"><input type="checkbox" class="ck" style="margin:0" data-c="clPart" data-p="${esc(p.path)}" ${S.clSkip[p.path] ? '' : 'checked'}><span class="mono" style="flex:1">${esc(p.path)}</span><span class="num small">${fmtB(p.bytes)}</span></label>`).join('') + '</div>' : '');
    }).join('') + '</div>';
  });
  return h + `<div class="actions"><button class="btn pri" data-a="clRun" ${total ? '' : 'disabled'}>${t('clClean')}</button><button class="btn" data-a="clRescan">${t('clRescan')}</button><span class="mute">${t('clSelected')}: <b style="color:var(--text)">${fmtB(total)}</b></span></div>`;
};

P.network = () => {
  let h = `<h1>${t('network')}</h1><p class="sub">${t('ntSub')}</p>`;
  const n = S.net;
  if (!n) { load('net', 'net'); return h; }
  const ads = n.info.adapters || [], act = ads.find(a => a.status === 'Up' && (a.gateway || []).length);
  h += `<div style="display:flex;justify-content:space-between;align-items:center"><h2 style="margin-top:4px">${t('ntAdapters')}</h2><div style="display:flex;gap:8px"><button class="btn sm" data-a="ntRefresh">${t('ntRefresh')}</button><button class="btn sm" data-a="openT" data-w="network">${t('ntOpen')}</button></div></div>`;
  h += (n.findings || []).map(f => `<div class="banner ${f.level}"><div class="g"><b>${esc(L(f.title))}</b><br><span class="small">${esc(L(f.text))}</span></div></div>`).join('');
  h += `<div class="grid" style="grid-template-columns:repeat(${Math.min(Math.max(ads.length,1),2)},1fr)">` + (ads.length ? ads.map(a => {
    const up = a.status === 'Up';
    return `<div class="card pad${a === act ? ' accent' : ''}"><div style="display:flex;justify-content:space-between;gap:10px"><div style="font-weight:650">${esc(a.name)}</div><span class="chip ${up ? 'MEASURED' : ''}">${a === act ? t('ntActive') : up ? 'Up' : t('ntDown')}</span></div>` +
      `<div class="small mute" style="margin:2px 0 10px">${esc(a.desc)}</div><table class="kv nk">` +
      `<tr><td>${t(a.wifi ? 'ntWifi' : 'ntWired')}</td><td>${a.mbps ? a.mbps + ' ' + t('ntMbps') : '—'}</td></tr>` +
      (up ? `<tr><td>IPv4</td><td>${esc((a.ipv4 || []).join(', ') || '—')}</td></tr><tr><td>${t('ntGw')}</td><td>${esc((a.gateway || []).join(', ') || '—')}</td></tr>` +
        `<tr><td>${t('ntDNS')}</td><td>${esc((a.dns || []).join(', ') || '—')} <span class="mute">· ${t(a.static ? 'ntStatic' : 'ntDhcp')}</span></td></tr>` : '') + `</table></div>`;
  }).join('') : `<div class="card empty">${t('ntNoAdapter')}</div>`) + '</div>';

  // latency
  h += `<h2>${t('ntPing')}</h2><p class="sub" style="margin-bottom:12px">${t('ntPingD')}</p>`;
  if (S.ping) {
    const r0 = S.ping[0];
    h += `<div class="card"><table class="t"><tr><th>${t('ntTarget')}</th><th class="num">${t('ntAvg')}</th><th class="num">${t('ntJit')}</th><th class="num">${t('ntMinMax')}</th><th class="num">${t('ntLoss')}</th></tr>` +
      S.ping.map(r => { const dead = r.lost === r.sent; return `<tr><td><div style="font-weight:600">${esc(L(r.label))}</div><div class="mono">${esc(r.target)}</div></td>` +
        (dead ? `<td class="num down" colspan="4">${t('ntFail')}</td>` : `<td class="num">${dec(r.avg)}</td><td class="num ${r.jitter > 5 ? 'down' : ''}">${dec(r.jitter)}</td><td class="num mute">${dec(r.min)} / ${dec(r.max)}</td><td class="num ${r.lost ? 'down' : 'mute'}">${Math.round(r.lost / r.sent * 100)}%</td>`) + '</tr>'; }).join('') + '</table>';
    const hints = [];
    if (r0 && L(r0.label) === t('ntGw') && r0.avg > 3 && act && !act.wifi) hints.push('ntHintRouter');
    else if (r0 && r0.avg > 3 && r0.target === ((act || {}).gateway || [])[0]) hints.push('ntHintRouter');
    if (S.ping.some(r => r.jitter > 5)) hints.push('ntHintJit');
    if (S.ping.some(r => r.lost > 0 && r.lost < r.sent)) hints.push('ntHintLoss');
    h += `<div class="more">${(hints.length ? hints : ['ntHintOK']).map(k => `<p>${t(k)}</p>`).join('')}</div></div>`;
  }
  h += `<div class="actions"><button class="btn pri" data-a="ntPing">${t(S.ping ? 'clRescan' : 'ntRun')}</button></div>`;

  // DNS
  h += `<h2>${t('ntDNSb')}</h2><p class="sub" style="margin-bottom:12px">${t('ntDNSbD')}</p>`;
  if (S.dnsb) {
    const prov = Object.fromEntries((n.providers || []).map(p => [p.id, p]));
    h += `<div class="card"><table class="t"><tr><th>DNS</th><th class="num">${t('ntMedian')}</th><th></th></tr>` + S.dnsb.map((r, i) => {
      const p = prov[r.id], cur = act && (act.dns || [])[0] === r.server;
      return `<tr><td><div style="font-weight:600">${esc(r.name)}${cur ? ` <span class="chip">${t('ntCurrent')}</span>` : ''}${i === 0 && r.median ? ' <span class="chip MEASURED">★</span>' : ''}</div><div class="small mute">${esc(r.server)}${p ? ' · ' + esc(L(p.note)) : ''}</div></td>` +
        `<td class="num ${r.median ? '' : 'down'}">${r.median || t('ntFail')}${r.failed && r.median ? ` <span class="small mute">(${r.failed}×)</span>` : ''}</td>` +
        `<td class="num">${p && act && !cur ? `<button class="btn sm" data-a="ntSetDns" data-p="${r.id}" ${S.st.admin ? '' : 'disabled title="' + esc(t('needAdminT')) + '"'}>${t('ntUse')}</button>` : ''}</td></tr>`;
    }).join('') + '</table></div>';
  }
  h += `<div class="actions"><button class="btn pri" data-a="ntDns">${t(S.dnsb ? 'clRescan' : 'ntBench')}</button>` +
    (act && act.static ? `<button class="btn" data-a="ntSetDns" data-p="auto" ${S.st.admin ? '' : 'disabled'}>${t('ntAuto')}</button>` : '') +
    `<button class="btn" data-a="ntFlush">${t('ntFlush')}</button></div>`;

  // tweaks and myths that belong here
  const tw = S.st.tweaks.filter(v => !v.myth && v.cat === 'network');
  h += `<h2>${t('ntTweaks')}</h2><div class="card">${tw.map(tweakRow).join('')}</div>`;
  const my = S.st.tweaks.filter(v => v.myth && /nagle|qos|autotuning|net_throttle/.test(v.id));
  h += `<h2>${t('ntMyths')}</h2><p class="sub" style="margin-bottom:12px">${t('ntMythsD')}</p><div class="card">` +
    my.map(v => `<div class="row click" data-a="go" data-to="legacy"><span class="dot ${v.status === 'on' ? 'good' : 'warn'}"></span><div class="g"><div class="t">${esc(L(v.short) || L(v.title))}</div><div class="d">${esc(L(v.why))}</div></div><span class="chip ${v.evidence}">${t(v.evidence)}</span></div>`).join('') +
    S.st.refused.filter(a => /Nagle|IPv6|Interrupt/.test(a.title.en)).map(a => `<div class="row"><span class="dot"></span><div class="g"><div class="t">${esc(L(a.title))}</div><div class="d">${esc(L(a.why))}</div></div><span class="chip ${a.evidence}">${t(a.evidence)}</span></div>`).join('') + '</div>';
  return h;
};

P.apps = () => {
  let h = `<h1>${t('apps')}</h1><p class="sub">${t('apSub')}</p>`;
  if (!S.apps) { load('apps', 'apps', t('apLoading'), list => list.forEach(a => { if (S.appSel[a.full] === undefined) S.appSel[a.full] = a.advice === 'remove'; })); return h; }
  if (!S.apps.length) return h + `<div class="card empty">${t('apNone')}</div>`;
  const cls = { remove:'PLAUSIBLE', optional:'' };
  const n = S.apps.filter(a => S.appSel[a.full]).length;
  h += '<div class="card">' + S.apps.map(a => `<label class="row"><input type="checkbox" class="ck" data-c="apSel" data-id="${esc(a.full)}" ${S.appSel[a.full] ? 'checked' : ''}>` +
    `<div class="g"><div class="t">${esc(L(a.title))}</div><div class="d">${esc(L(a.note))}</div><div class="chips"><span class="chip ${cls[a.advice]}">${t(a.advice === 'remove' ? 'apRemoveV' : 'optional')}</span><span class="chip mono" style="border:0;padding:0">${esc(a.name)}</span></div></div></label>`).join('') + '</div>';
  return h + `<div class="actions"><button class="btn pri" data-a="apRun" ${n ? '' : 'disabled'}>${t('apRemove')} (${n})</button></div>`;
};

P.cs2 = () => {
  let h = `<h1>Counter-Strike 2</h1><p class="sub">${t('csSub')}</p>`;
  const c = S.cs2;
  if (!c) { load('cs2', 'cs2'); return h; }
  if (!c.found) return h + `<div class="card empty"><b>${t('csNotFound')}</b><br>${t('csNotFoundD')}</div>`;
  if (c.gameRunning) h += `<div class="banner"><div class="g">${t('csGameRun')}</div></div>`;
  else if (c.steamRunning) h += `<div class="banner"><div class="g">${t('csSteamRun')}</div></div>`;
  const ck = k => `<input type="checkbox" class="ck" data-c="csSel" data-id="${k}" ${S.cs[k] ? 'checked' : ''} style="margin:0 8px 0 0;vertical-align:-3px">`;
  const vBad = (c.video || []).filter(r => !r.ok).length, lBad = c.launchKnown && c.launch !== c.launchWant, cBad = !(c.cfgInstalled && c.cfgCurrent);
  h += `<h2>${vBad ? ck('video') : ''}${t('csVideo')}</h2><div class="card">`;
  if (!(c.video || []).length) h += `<div class="empty">${t('csNoVideo')}</div>`;
  else h += `<table class="t"><tr><th>${t('setting')}</th><th>${t('current')}</th><th>${t('target')}</th><th></th></tr>` + c.video.map(r =>
    `<tr><td><div style="font-weight:600">${esc(L(r.label))}</div><div class="small mute" style="max-width:440px">${esc(L(r.why))}</div></td><td class="mono">${esc(r.current)}</td><td class="mono">${r.ok ? '' : esc(r.want)}</td><td><span class="chip ${r.warn ? 'PLAUSIBLE' : r.ok ? '' : r.evidence}">${r.warn ? t('note') : r.ok ? t('csOK') : t(r.evidence)}</span></td></tr>`).join('') + '</table>';
  h += `</div><h2>${lBad ? ck('launch') : ''}${t('csLaunch')}</h2><div class="card pad">` +
    `<div class="small mute">${t('csLaunchCur')}</div><pre>${esc(c.launch || t('csLaunchEmpty'))}</pre>` +
    (lBad ? `<div class="small mute" style="margin-top:10px">${t('csLaunchNew')}</div><pre>${esc(c.launchWant || t('csLaunchEmpty'))}</pre>` : `<div class="mute" style="margin-top:8px">${t('csLaunchOK')}</div>`) +
    (c.flags || []).filter(f => f.verdict !== 'keep').map(f => `<div style="display:flex;gap:10px;margin-top:10px"><span class="chip ${f.verdict === 'remove' ? 'HARMFUL' : 'PLAUSIBLE'}">${t(f.verdict)}</span><div><span class="mono" style="color:var(--text)">${esc(f.flag)}</span><div class="small mute">${esc(L(f.why))}</div></div></div>`).join('') + '</div>';
  h += `<h2>${cBad ? ck('autoexec') : ''}${t('csCfg')}</h2><div class="card pad"><p class="mute" style="margin:0 0 10px">${cBad ? t('csCfgD') : t('csCfgOn')}</p><pre>${esc(c.cfgText)}</pre></div>`;
  const any = (vBad && S.cs.video) || (lBad && S.cs.launch) || (cBad && S.cs.autoexec);
  h += `<div style="display:flex;gap:12px;align-items:center;margin-top:18px"><button class="btn pri" data-a="csApply" ${any && !c.gameRunning ? '' : 'disabled'}>${t('csApply')}</button>` +
    `<button class="btn" data-a="csRestore" ${c.backups ? '' : 'disabled'}>${t('csRestore')}</button><span class="mute small">${t('backups')}: ${c.backups}</span></div>`;
  const k = c.core0;
  if (k) {
    h += `<h2>${t('c0Title')}</h2><div class="card"><div class="row"><div class="g"><div class="d" style="max-width:720px;margin-top:0">${t('c0Desc')}</div>` +
      `<div class="chips"><span class="chip MEASURED">${t('MEASURED')}</span><span class="chip EXPERIMENTAL">${t('EXPERIMENTAL')}</span>${k.supported ? `<span class="chip">${t('c0Skips')}: ${esc(k.skips)} · ${t('c0Left')} ${k.left}</span>` : ''}</div>` +
      (k.supported ? '' : `<div class="d" style="margin-top:8px;color:var(--warn)">${esc(L(k.reason))}</div>`) +
      (k.supported && k.foreign ? `<div class="d" style="margin-top:8px;color:var(--warn)">${t('c0Foreign')}</div>` : k.supported && k.enabled ? `<div class="d" style="margin-top:8px;color:var(--ok)">${t(k.active ? 'c0Active' : 'c0Wait')}</div>` : '') +
      `</div><button class="sw ${k.enabled ? 'on' : ''}" data-a="c0Toggle" ${k.supported || k.enabled ? '' : 'disabled'}></button></div>` +
      `<div class="more"><p>${t('c0How')}</p><p style="margin:0">${t('c0Scope')}</p></div></div>`;
  }
  h += `<h2>${t('csDriver')}</h2><div class="card">` + c.driver.map(a => `<div class="row"><div class="g"><div class="t">${esc(L(a.title))}</div><div class="d">${esc(L(a.why))}</div></div><span class="chip ${a.evidence}">${t(a.evidence)}</span></div>`).join('') + '</div>';
  return h;
};


const pctCell = (v, measured) => !measured ? '<td class="num mute">—</td>' : `<td class="num ${Math.abs(v) < 2 ? 'mute' : v > 0 ? 'up' : 'down'}">${v > 0 ? '+' : v < 0 ? '−' : ''}${dec(Math.abs(v).toFixed(1))}%</td>`;
const VCHIP = { gain:'MEASURED', none:'PLACEBO', harm:'HARMFUL', mixed:'PLAUSIBLE' };
P.lab = () => {
  let h = `<h1>${t('lab')}</h1><p class="sub">${t('lbSub')}</p>`;
  const d = S.lab;
  if (!d) { load('lab', 'lab'); return h; }
  const sign = v => (v > 0 ? '+' : '') + dec(v.toFixed(1)) + '%';
  h += `<div class="grid" style="grid-template-columns:2fr 1fr"><div class="card pad"><div class="small mute">${t('lbRig')}</div><div style="font-weight:600;margin:2px 0 10px">${esc(d.rig)}</div><div class="small mute">${t('lbMethod')}</div><div class="small" style="color:#c3c7cd">${t('lbMethodD')}</div></div>` +
    `<div class="card pad"><div class="small mute">${t('lbTotal')}</div><div style="font-size:26px;font-weight:650;line-height:1.2;margin-top:4px" class="up">${sign(d.total[1])} <span class="small mute" style="font-weight:400">P1</span></div>` +
    `<div class="small mute" style="margin-top:2px">${t('avg')} ${sign(d.total[0])} · P0.1 ${sign(d.total[2])}</div><div class="small mute" style="margin-top:12px">${t('lbFake')}</div><div class="small" style="color:#c3c7cd">${t('lbFakeD')}</div></div></div>`;
  h += `<div class="tabs" style="margin-top:20px"><button class="tab ${S.labAll ? '' : 'on'}" data-a="labAll" data-v="">${t('lbHere')}</button><button class="tab ${S.labAll ? 'on' : ''}" data-a="labAll" data-v="1">${t('lbAll')}</button></div>`;
  const order = { gain:0, mixed:1, harm:2, none:3 };
  ['windows','hardware','bios','amd'].forEach(g => {
    const items = d.items.filter(it => it.group === g && (S.labAll || it.applies)).sort((a, b) => order[a.verdict] - order[b.verdict] || b.p1 - a.p1);
    if (!items.length) return;
    h += `<h2>${t('lbG_' + g)}</h2><div class="card"><table class="t"><tr><th>${t('lbChange')}</th><th class="num">${t('avg')}</th><th class="num">P1</th><th class="num">P0.1</th></tr>` + items.map(it => {
      const open = S.open['l' + it.id];
      const st = it.status ? `<span class="chip ${it.status === 'ok' ? 'MEASURED' : 'PLAUSIBLE'}">${esc(L(it.statusT))}</span>` : '';
      return `<tr class="click" data-a="open" data-id="l${it.id}" style="cursor:pointer${it.applies ? '' : ';opacity:.55'}"><td><div style="font-weight:600">${esc(L(it.title))}</div><div class="chips"><span class="chip ${VCHIP[it.verdict]}">${t('v_' + it.verdict)}</span>` +
        (it.applies ? (it.how !== 'none' ? `<span class="chip">${t('how_' + it.how)}</span>` : '') : `<span class="chip">${esc(L(it.na))}</span>`) + st + (it.measured ? '' : `<span class="chip">${t('lbNoData')}</span>`) + `</div>` +
        (open ? `<div class="small" style="color:#c3c7cd;margin-top:8px;max-width:640px">${esc(L(it.note))}</div>` + (it.go && it.applies ? `<div style="margin-top:8px"><button class="btn sm" data-a="go" data-to="${it.go}">${t('lbOpen')}</button></div>` : '') : '') +
        `</td>${pctCell(it.avg, it.measured)}${pctCell(it.p1, it.measured)}${pctCell(it.p01, it.measured)}</tr>`;
    }).join('') + '</table></div>';
  });
  h += `<p class="small mute" style="margin-top:18px">${t('lbSrc')}: <span class="mono">${esc(d.source)}</span><br>${t('lbVideo')}: <span class="mono">${esc(d.video)}</span></p>`;
  return h;
};

// metric: [key, label, getter, lowerIsBetter (null = informational), noise %]
const METRICS = [
  ['m_timer', s => s.timerMs, true, 1], ['m_sleep', s => s.sleepP50, true, 8, s => s.sleepP50 + ' / ' + s.sleepP99],
  ['m_cpu', s => s.cpuMs, true, 2], ['m_mem', s => s.memGBs, false, 4], ['m_busy', s => s.busyPct, true, 25],
  ['m_dpc', s => +(s.dpcPct + s.intrPct).toFixed(3), true, 25], ['m_procs', s => s.procs, true, 3], ['m_ram', s => s.memUsedMB, true, 4],
  ['m_boot', s => s.bootMs ? +(s.bootMs / 1000).toFixed(1) : 0, true, 8], ['m_tw', s => s.applied, null, 0],
];
function deltaCell(a, b, lower, noise) {
  if (lower === null || !a || !b) return '<td class="num mute">—</td>';
  const p = (b - a) / a * 100;
  if (Math.abs(p) <= noise) return `<td class="num mute">${p >= 0 ? '+' : ''}${dec(p.toFixed(1))}% · ${t('noise')}</td>`;
  const good = lower ? p < 0 : p > 0;
  return `<td class="num ${good ? 'up' : 'down'}">${p >= 0 ? '+' : ''}${dec(p.toFixed(1))}% · ${t(good ? 'better' : 'worse')}</td>`;
}
P.bench = () => {
  let h = `<h1>${t('bench')}</h1><p class="sub">${t('bnSub')}</p>`;
  const b = S.bench;
  if (!b) { load('bench', 'bench', null, d => { const n = d.snapshots.length; S.A = n > 1 ? d.snapshots[n - 2].id : null; S.B = n ? d.snapshots[n - 1].id : null; }); return h; }
  h += `<div style="display:flex;gap:10px;margin-bottom:6px"><input id="bnLabel" class="btn" style="flex:0 0 300px;cursor:text;user-select:text" placeholder="${t('bnLabel')}"><button class="btn pri" data-a="bnTake">${t('bnTake')}</button></div>`;
  h += `<h2>${t('bnSnap')}</h2>`;
  if (!b.snapshots.length) h += `<div class="card empty">${t('bnNone')}</div>`;
  else {
    const opt = sel => b.snapshots.map(s => `<option value="${s.id}" ${s.id === sel ? 'selected' : ''}>${esc(s.label || '—')} · ${fmtT(s.time)}</option>`).join('');
    const A = b.snapshots.find(s => s.id === S.A), B = b.snapshots.find(s => s.id === S.B) || b.snapshots[b.snapshots.length - 1];
    const pick = (k, cur) => `<select class="btn sm" data-c="bnPick" data-k="${k}" style="max-width:230px">${k === 'A' ? '<option value="">—</option>' : ''}${opt(cur)}</select>`;
    h += `<div class="card"><table class="t"><tr><th>${t('metric')}</th><th class="num">${pick('A', S.A)}</th><th class="num">${pick('B', B.id)}</th><th class="num">${t('delta')}</th></tr>` +
      METRICS.map(([k, get, lower, noise, show]) => `<tr><td>${t(k)}</td><td class="num">${A ? dec(show ? show(A) : get(A)) : '—'}</td><td class="num">${dec(show ? show(B) : get(B))}</td>${A ? deltaCell(get(A), get(B), lower, noise) : '<td class="num mute">—</td>'}</tr>`).join('') +
      `</table></div><div style="margin-top:10px"><button class="btn sm danger" data-a="bnDel" data-id="${B.id}">${t('del')}: ${esc(B.label || fmtT(B.time))}</button></div>`;
  }
  h += `<h2>${t('bnFrames')}</h2><p class="sub" style="margin-bottom:12px">${t('bnFramesD')}</p><input type="file" id="bnFile" accept=".json,.csv,.txt" multiple style="display:none"><button class="btn" data-a="bnPickFile">${t('bnImport')}</button>`;
  if (b.runs.length) {
    const base = b.runs[0], p1 = r => r.p1 || (r.p99ms ? +(1000 / r.p99ms).toFixed(1) : 0);
    const d = (v, r) => r === base || !isFinite(v) ? '' : ` <span class="${v > 0 ? 'up' : v < 0 ? 'down' : 'mute'} small">${v > 0 ? '+' : ''}${dec(v.toFixed(1))}%</span>`;
    h += `<div class="card" style="margin-top:12px"><table class="t"><tr><th>${t('name')}</th><th class="num">${t('frames')}</th><th class="num">${t('avg')}</th><th class="num">${t('mP1')}</th><th class="num">${t('mP01')}</th><th class="num">${t('low1')}</th><th></th></tr>` +
      b.runs.map(r => `<tr><td>${esc(r.label)}<div class="small mute">${fmtT(r.time)}</div></td><td class="num">${r.frames}</td><td class="num">${dec(r.avgFps)}${d((r.avgFps - base.avgFps) / base.avgFps * 100, r)}</td><td class="num">${dec(p1(r))}${d((p1(r) - p1(base)) / p1(base) * 100, r)}</td><td class="num">${dec(r.p01 || '—')}${r.p01 && base.p01 ? d((r.p01 - base.p01) / base.p01 * 100, r) : ''}</td><td class="num">${dec(r.low1)}${d((r.low1 - base.low1) / base.low1 * 100, r)}</td><td class="num"><button class="btn sm" data-a="bnDel" data-id="${r.id}">×</button></td></tr>`).join('') + '</table></div>';
    const ss = b.series || [];
    if (ss.length > 1) {
      const A = ss.find(x => x.name === S.sA) || ss[0], B = ss.find(x => x.name === S.sB) || ss[ss.length - 1];
      const pick = (k, cur) => `<select class="btn sm" data-c="bnSer" data-k="${k}" style="max-width:240px">${ss.map(x => `<option value="${esc(x.name)}" ${x === cur ? 'selected' : ''}>${esc(x.name)} · ${x.n}</option>`).join('')}</select>`;
      const c = S.cmp && S.cmp.a === A.name && S.cmp.b === B.name ? S.cmp.r : null;
      if (!c && A !== B) guard(async () => { S.cmp = { a: A.name, b: B.name, r: await api('bench/compare', { a: A.name, b: B.name }) }; render(); });
      const cell = m => !m ? '<td class="num mute">…</td>' : m.verdict === 'few' ? `<td class="num mute">${m.a && m.b ? (m.pct > 0 ? '+' : '') + dec(m.pct.toFixed(1)) + '% · ' : ''}${t('bnFew')}</td>` :
        m.verdict === 'noise' ? `<td class="num mute">${m.pct > 0 ? '+' : ''}${dec(m.pct.toFixed(1))}% · ${t('noise')}</td>` : `<td class="num ${m.verdict === 'better' ? 'up' : 'down'}">${m.pct > 0 ? '+' : ''}${dec(m.pct.toFixed(1))}% · ${t(m.verdict)}</td>`;
      const sd = v => v ? ` <span class="small mute">±${dec(v)}</span>` : '';
      h += `<h2>${t('bnSeries')}</h2><p class="sub" style="margin-bottom:12px">${t('bnSeriesD')}</p><div class="card"><table class="t"><tr><th>${t('metric')}</th><th class="num">${pick('sA', A)}</th><th class="num">${pick('sB', B)}</th><th class="num">${t('delta')}</th></tr>` +
        `<tr><td>${t('runsN')}</td><td class="num">${A.n}</td><td class="num">${B.n}</td><td></td></tr>` +
        `<tr><td>${t('mP1')}</td><td class="num">${dec(A.p1)}${sd(A.p1Sd)}</td><td class="num">${dec(B.p1)}${sd(B.p1Sd)}</td>${cell(c && c.p1)}</tr>` +
        `<tr><td>${t('mP01')}</td><td class="num">${dec(A.p01 || '—')}${sd(A.p01Sd)}</td><td class="num">${dec(B.p01 || '—')}${sd(B.p01Sd)}</td>${cell(c && c.p01)}</tr>` +
        `<tr><td>${t('avg')}</td><td class="num">${dec(A.avg)}${sd(A.avgSd)}</td><td class="num">${dec(B.avg)}${sd(B.avgSd)}</td>${cell(c && c.avg)}</tr></table>` +
        (c && A !== B ? `<div class="more"><b>${t('bnVerdict')}:</b> ${t({ better:'bnKeep', worse:'bnDrop', noise:'bnSame', few:'bnMore' }[c.p1.verdict])}</div>` : '') + '</div>';
    }
  }
  return h;
};

P.history = () => {
  const j = S.st.journal.slice().reverse();
  let h = `<h1>${t('history')}</h1><p class="sub">${t('hsSub')}</p><div style="display:flex;gap:10px;margin-bottom:16px">` +
    `<button class="btn danger" data-a="revertAll" ${j.some(e => !e.reverted) ? '' : 'disabled'}>${t('revertAll')}</button><button class="btn" data-a="openT" data-w="data">${t('openData')}</button><button class="btn" data-a="openT" data-w="restore">${t('sysRestore')}</button></div>` +
    (S.st.journalErr ? `<div class="card" style="color:var(--warn);margin-bottom:16px">${t('hsBroken')}<br><span class="mono small">${esc(S.st.journalErr)}</span></div>` : '');
  if (!j.length) return h + `<div class="card empty">${t('hsEmpty')}</div>`;
  return h + '<div class="card">' + j.map(e => `<div class="row click" data-a="open" data-id="j${e.id}"><div class="g"><div class="t" style="${e.reverted ? 'color:var(--mute);text-decoration:line-through' : ''}">${esc(L(e.title))}</div><div class="d">${fmtT(e.time)} · ${e.manual ? t('hsManual') : e.changes.length + ' ' + tn('changes', e.changes.length)}${e.reverted ? ' · ' + t('reverted') : ''}${e.partial ? ' · <span style="color:var(--warn)">' + t('hsPartial') + '</span>' : ''}</div></div>${e.reverted ? '' : e.manual ? `<button class="btn sm" data-a="openT" data-w="store:${esc(e.manual)}">${t('apReinstall')}</button>` : `<button class="btn sm" data-a="revert" data-e="${e.id}">${t('undo')}</button>`}</div>` +
    (S.open['j' + e.id] ? `<div class="more"><table class="kv">${e.changes.map(c => `<tr><td>${esc(c.action.kind === 'reg' ? c.action.key + ' → ' + c.action.name : c.action.svc || c.action.setting || c.action.name || c.action.kind)}</td><td>${esc(fmtState(c.before))}</td><td>${esc(fmtState(c.after))}</td></tr>`).join('')}</table></div>` : '')).join('') + '</div>';
};
const fmtState = s => !s.exists ? '—' : (s.val.t === 'dword' || s.val.t === 'qword') ? String(s.val.n || 0) : (s.val.s || '');

const loading = {};
function load(key, path, txt, after, body) {
  if (loading[key]) return;
  loading[key] = true;
  guard(async () => { try { const d = await api(path, body); if (after) after(d); S[key] = d; render(); } finally { loading[key] = false; } }, txt);
}

function render() {
  if (!S.st) return;
  const legacyN = S.st.tweaks.filter(v => v.myth && (v.status === 'off' || v.status === 'partial')).length;
  const groups = [['grpOpt', ['overview','tweaks','network','cs2']], ['grpCare', ['cleanup','startup','apps','legacy']], ['grpProof', ['lab','bench','history']]];
  $('nav').innerHTML = groups.map(([g, ps]) => `<div class="ng">${t(g)}</div>` + ps.map(p =>
    `<a data-a="nav" data-p="${p}" class="${S.page === p ? 'on' : ''}"><span class="ni">${ico(p)}${t(p)}</span>${p === 'legacy' && legacyN ? `<b>${legacyN}</b>` : ''}</a>`).join('')).join('');
  $('bname').textContent = APP(); document.title = APP();
  $('adm').innerHTML = `<span class="dot ${S.st.admin ? 'good' : 'warn'}" style="display:inline-block;margin:0 6px 1px 0"></span>${t(S.st.admin ? 'admin' : 'noadmin')}`;
  $('ver').textContent = 'v' + S.st.version;
  document.querySelectorAll('#lang button').forEach(b => b.classList.toggle('on', b.dataset.lang === S.lang));
  document.documentElement.lang = S.lang;
  const main = document.querySelector('main'), y = main.scrollTop;
  $('page').innerHTML = P[S.page]();
  main.scrollTop = y;
}

// ───── actions ─────
function rpLine(rp) {
  if (!rp || !rp.status) return '';
  const tm = rp.time && fmtT(rp.time) ? ` (${esc(fmtT(rp.time))})` : '';
  if (rp.status === 'created') return `<p class="mute">${t('rpCreated').replace('{time}', tm)}</p>`;
  if (rp.status === 'recent') return `<p class="mute">${t('rpRecent').replace('{time}', tm)}</p>`;
  const why = rp.reason ? esc(rp.reason) : t(rp.why === 'noadmin' ? 'rpNoAdmin' : rp.why === 'noresult' ? 'rpNoResult' : 'rpUnknown');
  return `<p style="color:var(--warn)">${t('rpFailed').replace('{reason}', why)}</p>`;
}
function showResults(res, rp) {
  const okc = res.filter(r => r.ok && !r.skipped), bad = res.filter(r => r.error && !r.skipped);
  let reboot = '';
  okc.forEach(r => { const v = byId(r.id); if (v && v.reboot === 'reboot') reboot = 'reboot'; else if (v && v.reboot && !reboot) reboot = 'relogin'; });
  modal(`<header><h3>${t('doneTitle')}</h3></header><div class="body"><p>${t('applied')}: <b>${okc.length}</b>${bad.length ? ` · ${t('failed')}: <b class="down">${bad.length}</b>` : ''}</p>` +
    bad.map(r => `<p class="small"><b>${esc(L((byId(r.id) || {}).title) || r.id)}</b><br>` + (r.hint
      ? `<span style="color:var(--warn)">${esc(L(r.hint))}</span><br><span class="mute">${esc(r.error)}</span><br><span class="chip link" data-a="goApps">${esc(t('apps'))} →</span>`
      : `<span class="down">${esc(r.error)}</span>`) + `</p>`).join('') +
    rpLine(rp) +
    (reboot ? `<p style="color:var(--warn)">${t(reboot === 'reboot' ? 'needReboot' : 'needRelogin')}</p>` : '') +
    `</div><footer><button class="btn pri" data-a="closeModal">${t('close')}</button></footer>`);
}
async function applyIds(ids, rp) {
  await guard(async () => {
    const r = await api('apply', { ids, restorePoint: !!rp });
    await refresh();
    const bad = r.results.filter(x => x.error && !x.skipped);
    if (ids.length > 1 || bad.length || (r.restorePoint && r.restorePoint.status !== 'created')) showResults(r.results, r.restorePoint);
    else { const v = byId(ids[0]); if (v && v.reboot) toast(t(v.reboot === 'reboot' ? 'needReboot' : 'needRelogin')); }
  }, rp ? t('creatingRP') : t('applying'));
}
function needAdmin(v) {
  if (!v.needsAdmin || S.st.admin) return false;
  modal(`<header><h3>${t('needAdminT')}</h3></header><div class="body"><p>${t('noadminBanner')}</p></div><footer><button class="btn" data-a="closeModal">${t('cancel')}</button><button class="btn pri" data-a="elevate">${t('restartAdmin')}</button></footer>`);
  return true;
}
const A = {
  nav: d => { S.page = d.p; if (d.p === 'cleanup') S.clean = null; if (d.p === 'apps') S.apps = null; if (d.p === 'network') S.net = null; if (d.p === 'startup') S.startup = null; if (d.p === 'cs2') S.cs2 = null; if (d.p === 'bench') { S.bench = null; S.cmp = null; } if (d.p === 'lab') S.lab = null; render(); document.querySelector('main').scrollTop = 0; refresh().catch(() => {}); },
  go: d => { if (d.to === 'storage') return A.openT({ w: 'storage' }); if (P[d.to]) A.nav({ p: d.to }); else { S.page = 'tweaks'; S.cat = 'all'; S.open[d.to] = true; render(); const el = document.querySelector(`[data-id="${d.to}"]`); if (el) el.scrollIntoView({ block:'center' }); } },
  open: d => { S.open[d.id] = !S.open[d.id]; render(); },
  cat: d => { S.cat = d.c; render(); },
  profile: d => { S.profile = +d.p; api('prefs', { profile: S.profile }).catch(() => {}); render(); },
  closeModal,
  elevate: () => guard(() => api('elevate')),
  openT: d => guard(() => api('open', { what: d.w })),
  plan: () => {
    const ids = S.st.plans[S.profile];
    modal(`<header><h3>${t('planTitle')} · ${t('p' + S.profile)}</h3><div class="mute small">${t('planNote')}</div></header><div class="body">` +
      ids.map(id => { const v = byId(id), dis = v.needsAdmin && !S.st.admin; return `<label class="li"><input type="checkbox" class="ck planck" value="${id}" ${dis ? 'disabled' : 'checked'}><div><div style="font-weight:600">${esc(L(v.title))}</div><div class="chips" style="margin-top:4px">${chips(v)}${dis ? `<span class="chip HIGH">${t('needAdminT')}</span>` : ''}</div></div></label>`; }).join('') +
      `</div><footer><label style="flex:1;display:flex;gap:8px;align-items:center" class="small mute"><input type="checkbox" class="ck" id="rp" style="margin:0" ${S.st.admin ? 'checked' : 'disabled'}>${t('restorePoint')}</label><button class="btn" data-a="closeModal">${t('cancel')}</button><button class="btn pri" data-a="planApply">${t('apply')}</button></footer>`);
  },
  planApply: () => { const ids = [...document.querySelectorAll('.planck:checked')].map(x => x.value), rp = $('rp').checked; closeModal(); if (ids.length) applyIds(ids, rp); },
  toggle: d => {
    const v = byId(d.id);
    if (needAdmin(v)) return;
    if (v.status === 'on') { if (v.entryId) A.revert({ e: v.entryId }); return; }
    if (['HIGH','MODERATE','EXPERIMENTAL'].includes(v.risk)) {
      modal(`<header><h3>${t('confirmRisk')}</h3></header><div class="body"><p><b>${esc(L(v.title))}</b></p><p>${esc(L(v.why))}</p><div class="chips" style="margin-bottom:14px">${chips(v)}</div></div><footer><button class="btn" data-a="closeModal">${t('cancel')}</button><button class="btn danger" data-a="applyOne" data-id="${v.id}">${t('iUnderstand')}</button></footer>`);
      return;
    }
    applyIds([v.id]);
  },
  goApps: () => { closeModal(); A.nav({ p: 'apps' }); },
  applyOne: d => { closeModal(); const v = byId(d.id); if (!needAdmin(v)) applyIds([d.id]); },
  legacyAll: () => applyIds(S.st.tweaks.filter(v => v.myth && (v.status === 'off' || v.status === 'partial') && (!v.needsAdmin || S.st.admin)).map(v => v.id), false),
  revert: d => guard(async () => { await api('revert', { entry: +d.e }); await refresh(); }, t('applying')),
  revertAll: () => guard(async () => { const r = await api('revertAll'); toast(t('revertedN') + ': ' + r.reverted); S.startup = null; await refresh(); }, t('applying')),
  stToggle: d => { const it = S.startup[+d.n]; guard(async () => { await api('startup/toggle', { id: it.id, enable: !it.enabled }); S.startup = await api('startup'); await refresh(); }); },
  clRescan: () => { S.clean = null; render(); },
  clAge: d => { S.clAge = +d.d; S.clean = null; render(); },
  ntRefresh: () => guard(async () => { S.net = await api('net', { refresh: true }); render(); }, t('applying')),
  ntPing: () => guard(async () => { S.ping = await api('net/ping'); render(); }, t('ntRunning')),
  ntDns: () => guard(async () => { S.dnsb = await api('net/dns'); render(); }, t('ntBenching')),
  ntFlush: () => guard(async () => { await api('net/flush'); toast(t('ntFlushed')); }),
  ntSetDns: d => { const act = (S.net.info.adapters || []).find(a => a.status === 'Up' && (a.gateway || []).length); if (!act) return;
    guard(async () => { const r = await api('net/setdns', { guid: act.guid, provider: d.p }); S.net = await api('net'); S.dnsb = null; toast(t('ntDnsSet')); await refresh(); }, t('applying')); },
  apRun: () => {
    const full = S.apps.filter(a => S.appSel[a.full]).map(a => a.full);
    modal(`<header><h3>${t('apps')}</h3></header><div class="body"><p>${t('apConfirm')}</p><p class="small mute">${S.apps.filter(a => S.appSel[a.full]).map(a => esc(L(a.title))).join(', ')}</p></div><footer><button class="btn" data-a="closeModal">${t('cancel')}</button><button class="btn danger" data-a="apConfirm">${t('apRemove')}</button></footer>`);
    A.apConfirm = () => { closeModal(); guard(async () => { const r = await api('apps/remove', { full }); toast(t('apRemoved') + ': ' + r.removed.length + (r.error ? ' · ' + r.error : ''), !!r.error); S.apps = null; await refresh(); }, t('applying')); };
  },
  clRun: () => {
    const ids = S.clean.filter(it => S.sel[it.id] && it.bytes > 0).map(it => it.id);
    const skip = Object.keys(S.clSkip).filter(k => S.clSkip[k]);
    const run = () => guard(async () => { const r = await api('cleanup/run', { ids, minAgeDays: S.clAge, skip }); toast(t('clDone') + ': ' + fmtB(r.reduce((a, x) => a + x.bytes, 0))); S.clean = null; render(); }, t('applying'));
    if (ids.includes('recycle')) { modal(`<header><h3>${t('cleanup')}</h3></header><div class="body"><p>${t('clRecycle')}</p></div><footer><button class="btn" data-a="closeModal">${t('cancel')}</button><button class="btn danger" data-a="clConfirm">${t('clClean')}</button></footer>`); A.clConfirm = () => { closeModal(); run(); }; }
    else run();
  },
  csApply: () => guard(async () => { await api('cs2/apply', S.cs); toast(t('csApplied')); S.cs2 = await api('cs2'); render(); }, t('applying')),
  csRestore: () => guard(async () => { await api('cs2/restore'); toast(t('csRestored')); S.cs2 = await api('cs2'); render(); }, t('applying')),
  bnTake: () => { const label = $('bnLabel').value.trim(); guard(async () => { const s = await api('bench/run', { label }); S.bench = await api('bench'); S.A = S.B; S.B = s.id; render(); }, t('bnRunning')); },
  bnDel: d => guard(async () => { await api('bench/delete', { id: +d.id }); S.bench = null; S.cmp = null; render(); }),
  bnPickFile: () => $('bnFile').click(),
  labAll: d => { S.labAll = !!d.v; render(); },
  c0Toggle: () => guard(async () => { S.cs2.core0 = await api('cs2/core0', { enable: !S.cs2.core0.enabled }); render(); }),
};

document.addEventListener('click', e => {
  const lb = e.target.closest('[data-lang]');
  if (lb) { S.lang = lb.dataset.lang; api('prefs', { lang: S.lang }).catch(() => {}); render(); return; }
  if (e.target === $('modal')) return closeModal();
  if (e.target.closest('input,select,label.li')) return;
  if (e.target.closest('label .chip.link')) e.preventDefault();
  const el = e.target.closest('[data-a]');
  if (!el || el.disabled) return;
  if (el.dataset.a !== 'open' && el.closest('.row.click') && el.closest('.row.click') !== el) e.stopPropagation();
  A[el.dataset.a](el.dataset, el);
});
document.addEventListener('change', e => {
  const el = e.target, c = el.dataset.c;
  if (c === 'clSel') { S.sel[el.dataset.id] = el.checked; render(); }
  else if (c === 'csSel') { S.cs[el.dataset.id] = el.checked; render(); }
  else if (c === 'clPart') { S.clSkip[el.dataset.p] = !el.checked; render(); }
  else if (c === 'apSel') { S.appSel[el.dataset.id] = el.checked; render(); }
  else if (c === 'bnPick') { S[el.dataset.k] = el.value ? +el.value : null; render(); }
  else if (c === 'bnSer') { S[el.dataset.k] = el.value; S.cmp = null; render(); }
  else if (el.id === 'bnFile' && el.files.length) {
    const files = [...el.files].sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true }));
    guard(async () => {
      for (const f of files) await api('bench/import', { label: f.name.replace(/\.[^.]+$/, ''), data: await f.text() });
      S.cmp = null; S.bench = await api('bench'); render();
    }, t('applying'));
  }
});
document.addEventListener('keydown', e => { if (e.key === 'Escape') closeModal(); });

(async () => {
  try {
    const p = await api('prefs');
    S.lang = p.lang || ((navigator.languages || [navigator.language || 'en']).some(l => /^(ru|uk|be|kk)/i.test(l)) ? 'ru' : 'en');
    if (p.profile) S.profile = p.profile;
    if (QP && P[QP]) S.page = QP;
    await refresh();
    setInterval(() => api('ping').catch(() => {}), 10000);
  } catch (e) { $('page').innerHTML = `<div class="card empty">${esc(e.message)}</div>`; }
})();
