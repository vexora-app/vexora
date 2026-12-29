'use strict';
const TOKEN = location.hash.slice(1);
const QP = new URLSearchParams(location.search).get('page');
history.replaceState(null, '', location.pathname);

const T = {
en: {
  lgFree:'Free', partlyOff:'Partly off', partlySet:'Partly set', clEmpty:'Empty…', emptyQ:'Empty the Recycle Bin?', emptyD:'{x} will be deleted for good. This cannot be undone.', emptyGo:'Empty Recycle Bin ({x})',
  unm:'Not in these folders', unmD:'System files and folders Windows does not let programs read', stFolder:'Shortcut in your Startup folder', stRuns:'Starts {x}', exOn:'Turn on', exOff:'Turn off',
  ovH1:'PC check', outN:'item is outside the norm|items are outside the norm', outNone:'Everything checked is within the norm', chNow:'VEXORA changes in effect: ', chNone:'VEXORA has changed nothing yet',
  cWhat:'Checked', cNow:'Now', cNorm:'Norm', gStab:'Stability', gSpeed:'Speed', alsoNoted:'Also noted', profLbl:'Settings profile', close:'Close', toData:'Test data',
  simple:'Home', mSimple:'Simple', mAdv:'Advanced', mTitle:'How would you like it?', mSub:'You can switch any time in the menu on the left.', mSimpleT:'Simple mode', mSimpleD:'What is wrong with the computer, in everyday words, and one button to fix.', mAdvT:'Advanced mode', mAdvD:'Every setting one by one, measurements and the journal.', mPick:'Choose', sSub:'', sFound:'Worth fixing', sOk:'No serious problems found.', sFix:'What the program can set up itself', sFixD:'Low risk, each can be undone', sFixBtn:'Show and fix', sFixNone:'Everything the program can set up itself is already set.', sUndo:'Put the settings back', sUndoD:'You see the list first', sClean:'Free up space', sRestore:'Restore defaults', sStartup:'Choose programs',
  naBlocked:'Not available', network:'Network', apps:'Apps', grpOpt:'Optimize', grpCare:'Maintain', grpProof:'Verify',
  ntSub:'Connection, latency to the router and the internet, DNS speed. DNS changes are journaled and undone with one button.',
  ntAdapters:'Network adapters', ntActive:'in use', ntDown:'not connected', ntWifi:'Wi‑Fi', ntWired:'Cable', ntSpeed:'Speed', ntGw:'Router', ntDNS:'DNS', ntDhcp:'from the router (DHCP)', ntStatic:'set by hand', ntMbps:'Mbit/s',
  ntPing:'Latency', ntPingD:'20 packets to each host. For games what matters is not only average ping but also jitter (how much it jumps) and loss.', ntRun:'Measure', ntRunning:'Measuring latency…',
  ntTarget:'Host', ntAvg:'Average, ms', ntJit:'Jitter, ms', ntLoss:'Loss', ntMinMax:'Min / max',
  ntHintRouter:'Over 3 ms to the router: the problem is inside the home (Wi‑Fi, cable or an overloaded router). The game server has nothing to do with it.', ntHintJit:'Ping jumps by more than 5 ms: in a game this feels like stutter. Common causes: Wi‑Fi, background downloads, a saturated line.', ntHintLoss:'Packets are lost: in a game that means teleports and shots that do not register. Check the cable and Wi‑Fi, then call your provider.', ntHintOK:'The network is fine: latency is steady and nothing is lost.',
  ntDNSb:'DNS speed', ntDNSbD:'DNS turns site names into addresses. It affects how fast sites open and launchers connect, not in-game ping.', ntBench:'Compare', ntBenching:'Comparing DNS servers…',
  ntMedian:'Median, ms', ntUse:'Use', ntCurrent:'current', ntAuto:'Back to router DNS', ntFlush:'Flush DNS cache', ntFlushed:'DNS cache flushed', ntDnsSet:'DNS changed', ntFail:'no reply',
  ntTweaks:'Network settings', ntMyths:'Network myths', ntMythsD:'Popular "network tweaks" that do not change in-game ping. Any found on this PC can be returned to defaults on the Old tweaks page.', ntOpen:'Windows network settings', ntNoAdapter:'No active connection found', ntRefresh:'Refresh',
  apSub:'Built-in Windows apps that can be removed without harming the system. Only a vetted list is shown: system components (Store, Photos, Calculator, Game Bar) are not on it and are never removed.',
  apRemove:'Remove selected', apNone:'No unwanted built-in apps found', apConfirm:'Apps are removed for the current user. Any of them can be reinstalled from Microsoft Store: the link stays in the journal. Continue?', apRemoved:'Apps removed', apReinstall:'Open in Store', apLoading:'Reading the app list…', apRemoveV:'remove',
  clAge:'Only files older than', clAgeDef:'default', clAge7:'7 days', clAge30:'30 days', clFolders:'folders', clG_system:'Windows', clG_apps:'Apps and browsers', clG_games:'Games and graphics',
  hsManual:'undone by reinstalling from the Store',
  lbSub:'What actually moves CS2 FPS: the open cs2kitchen data set, recomputed from the raw frame logs. Percentages are the change against the previous step on the author\'s rig. Other hardware will give other numbers, so every item says whether it applies to this PC and what can be done about it.',
  lbRig:'Rig', lbMethod:'How to read this', lbMethodD:'The main metrics are P1 and P0.1 (99th and 99.9th percentile: the FPS at the edge of the worst 1% and 0.1% of frames); they decide smoothness. Average FPS in this data set swings by 14% with P1 unchanged and is not treated as proof. Run-to-run spread is about ±1%, so anything under 2% counts as noise. The steps are cumulative: each is compared with the previous one.',
  lbTotal:'From clean Windows to the best configuration', lbFake:'How results get faked', lbFakeD:'Kicking the bots from the benchmark map or leaving the console open: both inflate FPS. Ask for a full recording of the run, not a screenshot.',
  lbAll:'All', lbHere:'For this PC', lbG_windows:'Windows and software', lbG_hardware:'Hardware', lbG_bios:'BIOS: any platform', lbG_amd:'BIOS: AMD AM5',
  v_gain:'gain', v_none:'no effect', v_harm:'harmful', v_mixed:'mixed', lbNoData:'no numbers', lbNA:'not for this PC',
  how_app:'in the app', how_bios:'by hand in the BIOS', how_manual:'by hand', lbOpen:'Open', lbSrc:'Source data', lbVideo:'Author\'s video', lbChange:'Change',
  c0Title:'Experiment: Keep CS2 off the first processor core', c0Desc:'The game is kept off the first physical core, where Windows services interrupts and system threads. In the open cs2kitchen test this gave +7…10% P1 on a Ryzen 9800X3D. On another CPU the effect can be zero or negative, so measure first.',
  c0Skips:'Logical processors the game does not use', c0Left:'left',
  c0Active:'The mask is applied to the running game.', c0Wait:'The mask will be applied when CS2 starts.', c0Foreign:'The game already has a mask set by another program (Process Lasso, for example). VEXORA leaves it alone.',
  c0How:'How to check: 5 runs of the same test with the option off, 5 with it on, load the logs into Measurements and compare the series. Keep it only if P1 gains more than noise.',
  c0Scope:'Works while VEXORA is open: the mask is set on every CS2 start and disappears when the game closes. Game files and the registry are not changed. For permanent use without VEXORA, the test\'s author uses a CPU affinity rule in Process Lasso.',
  bnSeries:'Series comparison', bnSeriesD:'Runs with the same name and a number at the end ("core0 on 1", "core0 on 2") form a series. A verdict is given only with three or more runs per series and a difference above noise.',
  bnFew:'too few runs', mP1:'P1', mP01:'P0.1', runsN:'Runs', bnVerdict:'Verdict on P1',
  bnKeep:'The change gives a gain: keep it.', bnDrop:'The change makes things worse: revert it.', bnSame:'The difference is within noise: the change does nothing.', bnMore:'At least 3 runs per series are needed.',
  overview:'Overview', tweaks:'Tweaks', legacy:'Old tweaks', startup:'Startup', cleanup:'Cleanup', cs2:'CS2', bench:'Measurements', 
  admin:'Administrator', noadmin:'No administrator rights', restartAdmin:'Restart as administrator',
  noadminBanner:'Everything can be viewed. Applying system changes needs administrator rights.',
  scanning:'Scanning hardware…', ovSub:'What was found on this PC and what is worth doing about it.',
  profile:'Profile', p0:'Windows default', p1:'Balanced', p2:'Competitive', p3:'Maximum',
  p0d:'Factory Windows values for the settings in the VEXORA catalog. Settings whose factory value is unknown are left alone — they are listed in the reset window.',
  undoAllD:'Undoes every VEXORA change from the journal — settings go back to what they were before VEXORA. These are not factory Windows values: that is “Windows default”.', undoAllHint:'Restores the state before VEXORA, not factory values',
  defN:'settings differ from factory', defNone:'Everything is at Windows defaults', defNoneD:'Catalog settings with a known factory value are already at their defaults.', defGo:'Restore Windows defaults', defTitle:'Windows default',
  defNote:'Writes the factory Windows values. VEXORA changes to these settings are undone first. The reset goes to the journal — it can be undone.', defUnknown:'Left alone — factory value unknown', defUnkN:'with an unknown factory value left alone', defVex:'changed by VEXORA', resetN:'Reset to default',
  nowIs:'Applied now', nowNone:'No active VEXORA changes', nowOther:'individual changes', partly:'Partly', nChanges:'VEXORA changes', willUndo:'change will be undone|changes will be undone', downAdmin:'Administrator rights required', downAdminS:'administrator rights required', downAdminD:'Undoing writes system settings, and VEXORA is running without administrator rights. Press “Restart as administrator” — Windows asks for permission, VEXORA opens again; then repeat.',
  downTo:'Go down to', downTo0:'Undo everything VEXORA did', downUndo:'undoes', downTitle:'Undo changes above the profile', downNote:'Only changes made by VEXORA are undone, newest first. Each can be applied again.',
  downKeep:'Was like this before VEXORA — left as is', downNone:'No VEXORA changes to undo', downNoneD:'Everything VEXORA changed is undone or was never applied: settings are as before VEXORA.', downGo:'Undo',
  p1d:'Only changes with a measured effect and no side effects.',
  p2d:'Adds power and latency settings with a plausible effect. Low risk.',
  p3d:'Adds turning off VBS kernel protection: the FPS gain depends on the PC, and Windows protection gets weaker.',
  changesReady:'change ready|changes ready', setN:'Windows and CS2 setting|Windows and CS2 settings', pm:'checked by measurements', pp:'not measured', pd:'with a direct effect', pl:'return Windows defaults', risk1:'No side effects.', risk2:'Low risk.', risk3:'Windows protection gets weaker.', nothingToDo:'Everything is already set', nothingToDoD:'There are no changes for this profile.',
  review:'Review and apply', findings:'Findings', system:'System',
  cpu:'Processor', gpu:'Graphics', ram:'Memory', display:'Monitor', os:'Windows', sysdrive:'System drive', free:'free', cores:'cores', threads:'threads',
  planTitle:'Change plan', planNote:'Every change is journaled and can be undone with one button.', restorePoint:'Create a restore point first', clPicked:'selected to clear', undoAskAdv:'Every change in this list will be undone, newest first.', clFound:'found',
  apply:'Apply', cancel:'Cancel', close:'Close', applying:'Applying…', creatingRP:'Creating a restore point and applying…',
  doneTitle:'Done', applied:'Applied', failed:'Failed', alreadySet:'Already set', legacyShort:'old tweak reverts',
  needReboot:'Some changes take effect after a restart.', needRelogin:'Some changes take effect after signing out and back in.',
  rpCreated:'Restore point created{time}.', rpRecent:'No new restore point: a recent one already exists{time}. Windows creates at most one per 24 hours.', rpFailed:'Restore point not created: {reason}. Nothing has been changed yet. Every change can still be undone in History.', rpNoAdmin:'no administrator rights', rpNoResult:'Windows reported no new point (System Protection may be off)', rpUnknown:'unknown reason',
  twSub:'Every tweak carries an evidence level. The switch applies it and undoes it.',
  all:'All', gaming:'Gaming', system_:'System', power:'Power', network:'Network', privacy:'Privacy', comfort:'Comfort', services:'Services', security:'Security',
  MEASURED:'Measured', PLAUSIBLE:'Not measured', PLACEBO:'Placebo', HARMFUL:'Harmful',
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
  revertedN:'Entries undone', undoAsk:'Everything in this list is put back, including changes made in Advanced mode.', undoKeep:'Not put back by this button: deleted temporary files (they are gone for good), removed apps (you can reinstall them from Microsoft Store), CS2 config files and the core 0 setting for the game (these two are restored in Advanced mode).', undoDo:'Put back', undoAdmin:'The program is running without administrator rights: some settings may not be put back.', changes:'change|changes', err:'Error',
  games:'Games', measure:'Measure', tools:'Tools', run:'Run', details:'Details', category:'Category', recovery:'Recovery', experiment:'Experiment', thisPC:'This PC', needsAttention:'Needs attention', recommended:'Recommended settings', normIs:'normal:', ovSubNew:'Speed and stability of this PC.', ps0:'Windows default', ps1:'Balanced', ps2:'Competitive', ps3:'Maximum', h_tweaks:'A switch applies a setting at once and takes it back.', h_old:'Leftovers of other optimizers and manual edits.', h_startup:'What starts together with Windows.', h_clean:'Temporary files that programs create again.', h_apps:'Built-in Windows apps that are safe to remove.', h_net:'Connection, latency and DNS.', h_games:'Game settings for latency and smoothness.', h_snap:'Measure, change, measure again.', h_frames:'Frame times recorded in a game, before and after.', h_ref:'What changed frame rate in open tests.', h_history:'Every change VEXORA made. Each can be undone.', tAll:'All', tRec:'Recommended', tOld:'Left by other tools', allCats:'All categories', stCount:'program starts with Windows|programs start with Windows', stOff:'Suggested to turn off', stOpt:'Your choice', stKeep:'Suggested to keep on', clFiles:'Temporary files', clVerb:'Clean', clCan:'can be cleared', apVerb:'Remove', appN:'app|apps', apSuggested:'Suggested to remove', ntTest:'Test connection', ntAgain:'Test again', ntNot:'Not measured yet', ntBest:'fastest', ntOnPC:'Found on this PC', gamesAll:'Windows settings that help every game are on Tweaks → Gaming.', toChange:'to change|to change', csClean:'Needs cleanup', csNotSet:'Not installed', c0Short:'Keeps the game off the first processor core.', mSnap:'System', mFrames:'Game frames', bnNoRuns:'No frame logs yet', bnFirst:'Take one before you change anything.', lab:'Test data', history:'History',
}};

Object.assign(T.en, {
  sugOff:'Suggested: off', sugMax:'Off only in the Maximum profile', sugNone:'Optional', offDoes:'Switched off:',
  clSafe:'safe to remove', clStorage:'See what takes space', restore:'Restore “{x}” to Windows default', restored:'Restored “{x}” to Windows default',
  rpStep:'Create a restore point', rpAsk:'No restore point', rpGo:'Continue without it',
  mFirst:'First measurement', mFirstD:'These are your starting numbers. Change settings, then measure again.', mSwing:'normal swing ±{n}%',
  mOnce:'One pair of measurements can differ by chance: repeat to confirm.', mRunning:'Measuring…',
  myths:'Myths and placebo', mythsSub:'For your information: nothing here to switch on.', mythTag:'Myth', harmTag:'Harmful',
  working:'Applying…', reverting:'Putting back…', done:'Done', started:'Starting…',
  clRec:'Recommendations', clBrowse:'Browse', clOf:'{x} of {y} used', lgClean:'Can be removed', lgProg:'Programs', lgYours:'Your files', lgWin:'Windows', lgOther:'Other', lgScan:'Measuring folders…',
  rTemp:'Temporary files and crash reports', rTempD:'Windows creates them again when needed', rBin:'Recycle Bin', rBinD:'Your own deleted files, check before emptying',
  rInst:'Old installers in Downloads', rInstD:'Setup files you have already run', rGfx:'Graphics and icon caches', rGfxD:'Games load slower once after removal',
  rCache:'App and browser caches', rCacheD:'Rebuilt the next time you use them', rReview:'Review…', rClean:'Clean', rNone:'Nothing to remove right now',
  brProg:'Apps and their data. Uninstall what you no longer use', brDir:'See what takes the most space', gbFree:'{x} free', stAlready:'Already off', prQ:'Search programs', prNoMatch:'No program matches',
  junk:'Junk', programs:'Programs', folders:'Large folders', fdSub:'What takes space on each drive. Nothing is deleted here.', fdScan:'Measuring folders, this can take a minute', drTitle:'Drives', sSpace:'Space and startup', drFree:'{x} free of {y}', drUsed:'{x}% used', drWin:'Windows', drLook:'Look inside', drJunk:'Junk is searched where Windows and apps keep it, mostly on {x}. “Look inside” shows the folders of any drive.', stIn:'{n} programs start with Windows', stIn1:'1 program starts with Windows', stOffer:'{n} of them can be switched off', stAllFine:'Nothing here needs to be switched off', sJunkD:'Temporary files and caches you can remove safely', sJunkT:'{x} of junk can be removed', sJunkNone:'No junk to remove', sJunkScan:'Looking for junk', prMeasured:'size measured on disk', fdOpen:'Open', fdOwn:'Files directly here ({n})', fdMore:'{n} smaller folders', fdMore1:'1 smaller folder', fdDenied1:'1 folder could not be read.', fdEmpty:'This folder is empty', fdNote:'Click a folder to look inside. Open shows it in Explorer. Sizes add up file sizes, so the Windows folder can look bigger than it is.', fdDenied:'{n} folders could not be read.', fnWindows:'Windows itself. Do not delete by hand.', fnPrograms:'Installed programs. Remove them on the Programs tab.', fnAppData:'Settings and data of your programs. Do not delete by hand.', fnUsers:'Your files and the settings of your programs.', fnYours:'Your own files. Look through them yourself.', fnBin:'Recycle Bin. Empty it on the Junk tab.', fnRestore:'Restore points. Windows manages this.', clFound2:'of junk found', clNoneFound:'No junk found', clSelectedN:'selected', dUsed:'Other files', dApps:'Programs', dJunk:'Junk', dFree:'Free',
  tierSafe:'Safe to remove', tierSafeD:'Temporary files Windows and programs no longer need. Ticked for you.',
  tierLater:'Comes back by itself', tierLaterD:'Caches. Removing them frees space now; they are rebuilt later.',
  tierCheck:'Look before removing', tierCheckD:'You downloaded or deleted these yourself. Check them first.',
  clNothingElse:'Nothing found in {n} more places.', clReview:'Remove this?', clPermanent:'deleted for good', clToBin:'moved to the Recycle Bin', clNow:'Removing', clFreed:'freed', clMoved:'moved to the Recycle Bin', clKeep:'Temporary files are ticked for you. Your own files are removed only if you tick them.',
  prSub:'Programs installed on this PC, biggest first. Removal runs the program’s own uninstaller.', prRemove:'Uninstall', prRunning:'The uninstaller is open. Finish it, then refresh.', prSettings:'Remove it in the Windows list that just opened.', prNone:'No programs found', prMore:'Show all {n}', prUnknown:'size unknown', prBuiltin:'Built-in Windows apps',
  h_measure:'See what your changes did: measure, change, measure again.', stepA:'Measure now', stepAD:'10 seconds: timer precision, processor and memory speed, processes and memory in use. Close other programs first.', stepB:'Change settings', stepBD:'Switch what you want in Tweaks or Startup. Restart if asked.', stepC:'Measure again', stepCD:'Same conditions: no programs running.', stepNeed:'Do step 1 first.', stepTake:'Measure', stepRedo:'Measure again', stepOpen:'Open Tweaks', stepRestart:'Start over', resTitle:'What changed', resNone:'No measurable difference. Differences this small happen between any two runs.', resBetter:'better', resWorse:'worse', resAll:'All numbers', resWas:'was', resNowV:'now', resChanges:'Settings changed between the two measurements:', resNoChanges:'No settings were changed between the two measurements, so the difference is ordinary variation.',
  h_tweaks:'A switch shows how things are now. Every change can be undone.', h_history:'Everything VEXORA changed on this PC.',
  applyRest:'Finish', isOff:'Already off', tech:'Technical details', regVal:'Windows value', notSet:'not set (Windows default)',
  wOn:'on', wOff:'off', wSet:'set', wNotSet:'not set', nowState:'Now', helps:'Helps',
  ev_MEASURED:'Effect confirmed by frame time measurements', ev_DIRECT:'Direct effect: the change itself is the result', ev_PLAUSIBLE:'Should help, given how Windows works; not measured', ev_PLACEBO:'No effect (placebo)', ev_HARMFUL:'Does harm',
  applyN:'Apply {n} change|Apply {n} changes',
  pgSmooth:'Smoothness and FPS', pgBg:'Less running in the background', pgComfort:'Privacy and comfort', pgOld:'Old tweaks: back to default', pgTakes:'Turns a feature off — check these',
  ntHintOne:'One host lost packets. One run is not enough to judge: test again.',
  ntPingD:'20 packets to each host: ping, jitter (how much it jumps) and loss.',
  lbOther:'On another PC', lbNoPromise:'The test author\'s measurement, not a promise for your PC. P1 is the frame rate in the slowest 1% of frames.',
  cmdLbl:'Start command', hsSetting:'Setting', hsBefore:'Before', hsAfter:'After', hsEmptySub:'Every change will appear here, with its own Undo.', openTw:'Open Tweaks',
  openBackup:'Open backup settings', openUpdate:'Open Windows Update', openDisplay:'Open display settings',
  csTick:'Tick what to change, then press Apply selected.', c0Now:'It works at once.',
  clBin:'Another {x} is in the Recycle Bin, counted only if you tick it.',
});

const S = { mode:'adv', net:null, ping:null, dnsb:null, apps:null, appSel:{}, clAge:0, clSkip:{}, page:'overview', st:null, open:{}, cat:'all', profile:2, startup:null, clean:null, sel:{}, cs2:null, lab:null, labAll:false, work:{}, menu:null, progs:null, locked:false, sA:null, sB:null, cmp:null, cs:{video:true,launch:true,autoexec:true}, bench:null, A:null, B:null, lang:'en',
  tab:{ tweaks:'all', cleanup:'files', measure:'snap' } };
const $ = id => document.getElementById(id);
const t = k => (T[S.lang][k] !== undefined ? T[S.lang][k] : k);
const L = o => o ? (o.en || '') : '';
// tn: word form for a number, forms split by '|' (one|other).
const tn = (k, n) => t(k).split('|')[n === 1 ? 0 : 1];
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const dec = v => String(v);
const fmtB = b => b >= 1073741824 ? dec((b/1073741824).toFixed(2))+' GB' : b >= 1048576 ? (b/1048576).toFixed(0)+' MB' : b > 0 ? Math.max(1,Math.round(b/1024))+' KB' : '0';
const fmtT = s => { const d = new Date(s); return isNaN(d) ? '' : d.toLocaleString('en-GB', {day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit'}); };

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
function closeModal() { if (S.locked) return; $('modal').classList.remove('show'); }

async function refresh() { S.st = await api('state'); render(); if (!S.st.infoReady) setTimeout(() => refresh().catch(() => {}), 700); }

const APP = () => (S.st && S.st.name) || 'VEXORA';
const ICON = {
  overview:'M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8M3 10a2 2 0 0 1 .709-1.528l7-6a2 2 0 0 1 2.582 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
  simple:'M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8M3 10a2 2 0 0 1 .709-1.528l7-6a2 2 0 0 1 2.582 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
  tweaks:'M10 5H3M12 19H3M14 3v4M16 17v4M21 12h-9M21 19h-5M21 5h-7M8 10v4M8 12H3',
  startup:'M12 2v10M18.4 6.6a9 9 0 1 1-12.77.04',
  cleanup:'m16 22-1-4M19 14a1 1 0 0 0 1-1v-1a2 2 0 0 0-2-2h-3a1 1 0 0 1-1-1V4a2 2 0 0 0-4 0v5a1 1 0 0 1-1 1H6a2 2 0 0 0-2 2v1a1 1 0 0 0 1 1M19 14H5l-1.973 6.767A1 1 0 0 0 4 22h16a1 1 0 0 0 .973-1.233zm-11 8 1-4',
  network:'M12 20h.01M2 8.82a15 15 0 0 1 20 0M5 12.859a10 10 0 0 1 14 0M8.5 16.429a5 5 0 0 1 7 0',
  games:'M6 11h4M8 9v4M15 12h.01M18 10h.01M17.32 5H6.68a4 4 0 0 0-3.978 3.59l-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258q-.01-.075-.017-.151A4 4 0 0 0 17.32 5',
  measure:'m12 14 4-4M3.34 19a10 10 0 1 1 17.32 0',
  history:'M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8M3 3v5h5M12 7v5l4 2',
  monitor:'M4 4h16a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM8 21h8M12 17v4',
  chip:'M6 6h12v12H6zM10 10h4v4h-4zM9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4',
  cable:'M9 2v4M15 2v4M7 6h10v6a5 5 0 0 1-10 0zM12 17v5',
  alert:'M12 8v5M12 16.5h0M12 3l10 18H2z', check:'M5 12.5l4.5 4.5L19 7.5', info:'M12 11v6M12 7.5h0M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18', disk:'M4 5h16v14H4zM4 14h16M16 17h0', chev:'M9 5l7 7-7 7',
  trash:'M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2',
  cache:'M13 2 3 14h9l-1 8 10-12h-9z',
  down:'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
  appsIcon:'M3 3h7v7H3zM14 3h7v7h-7zM14 14h7v7h-7zM3 14h7v7H3z',
  folder:'M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z',
  drive:'M22 12H2M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11zM6 16h.01M10 16h.01',
};
const ico = (k, n) => `<svg viewBox="0 0 24 24" width="${n || 16}" height="${n || 16}" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${ICON[k] || ''}"/></svg>`;

// ───── one page grammar: header, group, row ─────
const head = (title, sub, actions) => `<header class="ph"><div class="g"><h1>${title}</h1>${sub ? `<p class="sub">${sub}</p>` : ''}</div>${actions ? `<div class="pa">${actions}</div>` : ''}</header>`;
const seg = (action, key, cur, items) => `<div class="seg" role="tablist">` + items.map(([v, label]) => `<button role="tab" aria-selected="${v === cur}" class="${v === cur ? 'on' : ''}" data-a="${action}" data-k="${key}" data-v="${v}">${label}</button>`).join('') + '</div>';
const group = (title, body, o = {}) => `<section class="gr">${title || o.action ? `<div class="gh"><h2>${title || ''}</h2>${o.action || ''}</div>` : ''}<div class="list">${body}</div>${o.note ? `<p class="gf">${o.note}</p>` : ''}</section>`;
const chev = (id, label) => `<button class="chev ${S.open[id] ? 'open' : ''}" data-a="open" data-id="${id}" aria-expanded="${!!S.open[id]}" aria-label="${esc(label || t('details'))}">${ico('chev')}</button>`;
// menu: our own drop-down — opens with motion, no native list. `items` = [[value, label]].
const menu = (name, cur, items, label) => { const on = S.menu === name, sel = items.find(x => String(x[0]) === String(cur)) || items[0];
  return `<div class="dd ${on ? 'open' : ''}"><button class="ddb" data-a="menu" data-n="${name}" aria-haspopup="listbox" aria-expanded="${on}" aria-label="${esc(label)}"><span>${esc(sel[1])}</span>${ico('chev', 14)}</button>` +
    `<div class="ddm" role="listbox">` + items.map(([v, l]) => `<button role="option" aria-selected="${String(v) === String(cur)}" data-a="pick" data-n="${name}" data-v="${esc(v)}">${ico('check', 14)}<span>${esc(l)}</span></button>`).join('') + `</div></div>`; };
function closeMenu() { S.menu = null; document.querySelectorAll('.dd.open').forEach(d => { d.classList.remove('open'); d.firstElementChild.setAttribute('aria-expanded', 'false'); }); }
// row: [check | icon] title + one line · value · one control · disclosure. `more` is shown only when opened.
function row(o) {
  const lead = o.icon ? `<span class="ic ${o.tone || ''}">${ico(o.icon)}</span>` : (o.lead || '');
  const text = `<div class="g"><div class="t">${o.title}</div>${o.desc ? `<div class="d ${o.one && !S.open[o.id] ? 'one' : ''}">${o.desc}</div>` : ''}</div>`;
  const body = o.pick ? `<label class="pick">${o.pick}${lead}${text}</label>` : lead + text;
  const click = o.more ? `data-a="open" data-id="${o.id}"` : (o.attrs || '');
  return `<div class="it ${click && !o.pick ? 'click' : ''} ${o.off ? 'off' : ''} ${o.cls || ''}" ${o.pick ? '' : click}>${body}${o.value ? `<span class="v">${o.value}</span>` : ''}${o.ctl || ''}${o.more ? chev(o.id, o.label) : ''}</div>` +
    (o.more ? `<div class="fold ${S.open[o.id] ? 'open' : ''}" ${S.open[o.id] ? '' : 'inert'}><div><div class="more">${o.more}</div></div></div>` : '');
}
const empty = (title, text, action) => `<div class="empty"><b>${title}</b>${text || ''}${action ? `<div class="ea">${action}</div>` : ''}</div>`;
// findings whose fix lives in Windows itself: explain first, then open the right settings page
const EXT = { backup:'openBackup', update:'openUpdate', display:'openDisplay' };
const goes = f => f.go && f.go !== 'lab' && !EXT[f.go];
// a tweak with a name is shown as the thing itself: its switch is on while the thing runs (tweak not applied)
const nameOf = v => L(v.name) || L(v.title);
const tick = () => `<span class="tick">${ico('check')}</span>`;
const sw = (cls, action, data, dis, title, label) => `<button class="sw ${cls}" role="switch" aria-checked="${cls === 'on'}" aria-label="${esc(label)}" data-a="${action}" ${data} ${dis ? 'disabled' : ''} ${title ? `title="${esc(title)}"` : ''}></button>`;
const btn = (label, action, data, cls, dis) => `<button class="btn ${cls || ''}" data-a="${action}" ${data || ''} ${dis ? 'disabled' : ''}>${label}</button>`;

const nameAct = it => { const v = byId(it.id); return v ? act(v) : L(it.title); };
// only FPS claims rest on frame-time measurements; other measured items have a direct effect
const evid = v => v.evidence === 'MEASURED' && v.goal !== 'fps' ? 'DIRECT' : v.evidence;
// meta: one quiet line instead of a row of chips
function meta(v) {
  const p = [t('ev_' + evid(v))];
  if (!v.myth) p.push(t('helps') + ': ' + t('g_' + v.goal));
  if (v.risk !== 'SAFE') p.push(t('risk') + ': ' + t(v.risk));
  if (v.reboot) p.push(t(v.reboot));
  if (!v.myth) p.push(v.tier ? t('inProfile') + ' “' + t('p' + v.tier) + '”' : t('manual'));
  return p.join(' · ');
}
function details(v) {
  const rows = v.details || [], on = v.status === 'on';
  const now = v.status === 'na' || v.myth ? '' : v.status === 'partial' ? t('partly') : L(v.name) ? t(on ? 'wOff' : 'wOn') : t(on ? 'wSet' : 'wNotSet');
  return (L(v.name) && !v.myth ? `<p>${t('offDoes')} ${esc(L(v.desc))}</p>` : '') + `<p>${esc(L(v.why))}</p>` + (L(v.takes) ? `<p class="tw">${esc(L(v.takes))}</p>` : '') +
    `<p class="meta">${now ? t('nowState') + ': ' + now + ' · ' : ''}${meta(v)}</p>` +
    (rows.length ? `<details class="tech"><summary>${t('tech')}</summary><table class="kv reg"><tr><th>${t('regVal')}</th><th>${t('current')}</th><th>${t('target')}</th></tr>` +
      rows.map(d => `<tr><td>${esc(d.label)}</td><td class="${d.ok ? 'yes' : 'no'}">${esc(d.current || t('notSet'))}</td><td>${esc(d.desired || t('notSet'))}</td></tr>`).join('') + '</table></details>' : '');
}
const WHAT = {gamedvr_off:'Windows records gameplay in the background', sticky_keys_off:'Pressing Shift five times opens a popup', mouse_accel_off:'The pointer moves further when the mouse moves faster', mpo_off:'Windows draws overlay windows in separate hardware layers', usb_suspend_off:'Idle USB devices are put to sleep', aspm_off:'The links to GPU and SSD sleep when idle', hibernate_off:'Saves the session to disk; takes space on the system drive', startup_delay_off:'Windows waits before starting your startup apps', edge_background_off:'Edge keeps running after you close it', wu_drivers_off:'Windows Update installs its own drivers', fast_startup_off:'Shutdown keeps the Windows core on disk for a faster boot', do_p2p_off:'Your PC uploads updates to other computers', ads_off:'Suggestions, ads and silently installed apps', start_web_search_off:'Start search also asks Bing', copilot_recall_off:'Windows AI assistant and screen snapshots', widgets_off:'News and weather panel on the taskbar', svc_telemetry:'Windows sends diagnostic data to Microsoft', svc_unused:'Fax, demo mode, offline maps, Remote Registry', svc_xbox:'Xbox sign-in, cloud saves and networking', svc_search:'Indexes files so search is instant', svc_print:'Needed for printing', vbs_off:'Protects the Windows core from attacks', activity_history_off:'Windows records which files and sites you open', tailored_off:'Tips based on your data and rating pop-ups', suggestions_off:'Promotions inside Settings and Start', wer_off:'Sends crash reports to Microsoft', background_apps_off:'Store apps work while closed', bsod_no_autoreboot:'The PC restarts by itself after a crash', transparency_off:'See-through taskbar, Start and windows', minimize_anim_off:'Windows slide when minimised'};
const RISKY = ['MODERATE','HIGH','EXPERIMENTAL'];
function tweakRow(v) {
  let ctl = '', value = '';
  const name = nameOf(v), thing = !!L(v.name), on = v.status === 'on';
  if (v.status === 'na') value = esc(L(v.na).length > 32 ? t('naBlocked') : L(v.na));
  else {
    // on = the thing is running. Set outside VEXORA: nothing to switch, so only say it.
    const part = v.status === 'partial', outside = on && !v.entryId, live = part ? thing : thing ? !on : on;
    const w = S.work[v.id];
    if (w) value = `<span class="st ${w.state}">${w.state === 'done' ? ico('check', 14) : ''}${t(w.text)}</span>`;
    else if (outside) value = `<span class="set">${ico('check', 14)}${t(thing ? 'isOff' : 'alreadySet')}</span>`;
    else if (part) value = `<span class="sug">${t(thing ? 'partlyOff' : 'partlySet')}</span>`;
    else if (thing && live && v.tier && v.tier !== 3) value = `<span class="sug">${t('sugOff')}</span>`;
    if (!outside) ctl = sw((w && w.state === 'busy' ? w.on : live) ? 'on' : '', 'toggle', `data-id="${v.id}"`, false, '', name);
    if (w && w.state === 'busy') ctl = ctl.replace('class="sw ', 'class="sw wait ');
  }
  const flag = RISKY.includes(v.risk) ? `<span class="tw">${t('risk')}: ${t(v.risk)}</span> · ` : v.evidence === 'HARMFUL' ? `<span class="tb">${t('HARMFUL')}</span> · ` : '';
  const why = v.status === 'na' && L(v.na).length > 32 ? `<p class="tw">${esc(L(v.na))}</p>` : '';
  return row({ id: v.id, cls: S.work[v.id] ? 'work-' + S.work[v.id].state : '', title: esc(name), desc: flag + (thing && WHAT[v.id] ? esc(WHAT[v.id]) + (v.tier === 3 ? ' · ' + t('sugMax') : '') : esc(L(v.desc))), one: true, value, ctl, more: why + details(v), label: name });
}
const byId = id => S.st.tweaks.find(x => x.id === id);
const about = f => { const s = ((f.title || {}).en || '') + ' ' + ((((f.row || {}).what) || {}).en || '');
  return /memory|RAM|XMP/i.test(s) ? 'chip' : /screen|monitor|refresh|Hz/i.test(s) ? 'monitor' : /drive|disk|space/i.test(s) ? 'disk' : /booster|leftover|tweaker/i.test(s) ? 'history' : /driver|graphics|GPU/i.test(s) ? 'chip' : 'alert'; };
const adminRow = () => S.st.admin ? '' : group('', row({ icon:'alert', tone:'warn', title: t('noadmin'), desc: t('noadminBanner'), ctl: btn(t('restartAdmin'), 'elevate') }));

// an old tweak is named after the harm; what VEXORA did is the opposite, so say that
const done = e => { const v = e.tweakId && byId(e.tweakId); return v && v.myth ? t('restored').replace('{x}', L(v.short) || L(v.title)) : L(e.title); };
const act = v => v.myth ? t('restore').replace('{x}', L(v.short) || L(v.title)) : L(v.title);

// ───── pages ─────
const P = {};
// a finding with a measured value: what, what it is now, what is normal, one button
function findingRow(f, n) {
  const r = f.row, bad = f.level === 'critical';
  const to = goes(f) ? `data-to="${f.go}"` : `data-p="${n}"`;
  return row({ icon: about(f), tone: bad ? 'bad' : 'warn', title: esc(L(r.what)),
    desc: `<span class="${bad ? 'tb' : 'tw'}">${esc(L(r.now))}</span>${L(r.note) ? ' · ' + esc(L(r.note)) : ''} · ${t('normIs')} ${esc(L(r.norm))}`,
    ctl: btn(esc(L(r.act)), goes(f) ? 'go' : 'howto', to) });
}
const noteRow = (f, n) => row({ icon: f.level === 'good' ? 'check' : 'info', tone: f.level === 'good' ? 'ok' : '', title: esc(L(f.title)), attrs: `data-a="howto" data-p="${n}"`, ctl: `<button class="chev" data-a="howto" data-p="${n}" aria-label="${esc(L(f.title))}">${ico('chev')}</button>` });
function systemRows(i) {
  const g = (i.gpus || [])[0] || {}, sp = (i.sticks || [])[0] || {};
  const vol = (i.volumes || []).find(v => /^c/i.test(v.letter)) || (i.volumes || [])[0];
  const kv = (k, v, s) => row({ title: t(k), value: esc(v), desc: s ? esc(s) : '' });
  return kv('cpu', i.cpu.replace(/\(R\)|\(TM\)|12th Gen |13th Gen |14th Gen /g, ''), `${i.cores} ${t('cores')} · ${i.threads} ${t('threads')}`) +
    kv('gpu', (g.name || '—').replace('NVIDIA GeForce ', ''), (g.vramMB ? Math.round(g.vramMB / 1024) + ' GB · ' : '') + (g.driverDate || '')) +
    kv('ram', Math.round(i.ramGB) + ' GB', `${(i.sticks || []).length} × ${Math.round(sp.capGB || 0)} GB · ${sp.configured || sp.speed || '?'} MHz`) +
    kv('display', `${i.display.w}×${i.display.h} · ${i.display.hz} Hz`, i.display.maxHz > i.display.hz ? 'max ' + i.display.maxHz + ' Hz' : '') +
    kv('os', i.os || 'Windows', i.build) +
    (vol ? kv('sysdrive', `${vol.freeGB.toFixed(0)} GB ${t('free')}`, `${vol.letter} ${vol.sizeGB.toFixed(0)} GB · ${vol.media || ''}`) : '');
}

P.overview = () => {
  const st = S.st, plan = st.plans[S.profile], dp = (st.down || [])[S.profile], down = dp ? dp.revert : [];
  const applied = st.applied || 0, active = st.active || 0, D = p => ((st.down || [])[p] || { revert: [] });
  const def = st.defaults || { change: [], unknown: [] };
  // rollback only when the chosen profile is lighter than the one in effect; “Windows default” = factory values
  const lighter = S.profile > 0 && S.profile < applied && down.length > 0;
  const primary = S.profile === 0 ? btn(t('defGo'), 'defaults', '', '', !(def.change.length || def.unknown.length))
    : lighter ? btn(`${t('downTo')} “${t('p' + S.profile)}”`, 'down', `data-p="${S.profile}"`)
    : btn(t('review'), 'plan', '', 'pri', !plan.length);
  let h = head(t('overview'), t('ovSubNew')) + adminRow();

  if (!st.infoReady) return h + `<div class="list">${empty(t('scanning'))}</div>`;
  const all = (st.findings || []).map((f, n) => [f, n]);
  const rows = all.filter(x => x[0].row), noted = all.filter(x => !x[0].row && x[0].level !== 'good');
  h += `<div class="sum"><span class="ic ${rows.length ? 'warn' : 'ok'}">${ico(rows.length ? 'alert' : 'check', 24)}</span><div class="g"><div class="n">${rows.length ? rows.length + ' ' + tn('outN', rows.length) : t('outNone')}</div>` +
    `<div class="mute">${active ? t('chNow') + active : t('chNone')}</div></div></div>`;
  const title = S.profile === 0 ? (def.change.length ? def.change.length + ' ' + t('defN') : t('defNone'))
    : lighter ? down.length + ' ' + tn('willUndo', down.length)
    : plan.length ? plan.length + ' ' + tn('setN', plan.length) : t('nothingToDo');
  const desc = S.profile && !lighter && plan.length ? t('risk' + S.profile)
    : S.profile === 0 && def.unknown.length ? t('p0d') : t('p' + S.profile + 'd');
  let body = `<div class="it">${seg('profile', '', String(S.profile), [0,1,2,3].map(p => [String(p), t('ps' + p) + (p && p === applied ? ' •' : '')]))}</div>` +
    row({ title, desc: esc(desc), ctl: (lighter && plan.length ? btn(t('review'), 'plan') : '') + primary });
  if (active) body += row({ title: t('nowIs') + ': ' + (applied ? '“' + t('p' + applied) + '”' : t('nowOther')), desc: active + ' ' + t('nChanges') + '. ' + t('undoAllHint'), ctl: btn(t('downTo0') + ` (${D(0).revert.length})`, 'down', 'data-p="0"', '', !D(0).revert.length) });
  [['stab','gStab'], ['speed','gSpeed']].forEach(([g, k]) => { const list = rows.filter(x => x[0].row.group === g);
    if (list.length) h += group(t(k), list.map(x => findingRow(...x)).join('')); });
  h += group(t('recommended'), body);
  if (noted.length) h += group(t('alsoNoted'), noted.map(x => noteRow(...x)).join(''));

  if (st.info.cpu) h += group(t('thisPC'), systemRows(st.info));
  return h;
};

// Simple mode: the safe profile without the leftovers of other boosters (they have their own button).
const basicPlan = () => (S.st.plans[1] || []).filter(id => !byId(id).myth);
P.simple = () => {
  const st = S.st, plan = basicPlan();
  let h = head(t('simple'), t('sSub')) + adminRow();
  if (!st.infoReady) return h + `<div class="list">${empty(t('scanning'))}</div>`;
  if (!S.drives) loadDrives();
  if (!S.startup) load('startup', 'startup');
  if (!S.clean) loadClean();
  const list = (st.findings || []).filter(f => f.level === 'critical' || f.level === 'warn');
  if (!S.progs) load('progs', 'programs');
  const own = { cleanup:['sClean','go','data-to="cleanup"'], startup:['sStartup','go','data-to="startup"'], legacy:['sRestore','legacyAll',''] };
  h += `<div class="sum"><span class="ic ${list.length ? 'warn' : 'ok'}">${ico(list.length ? 'alert' : 'check', 24)}</span><div class="g"><div class="n">${list.length ? list.length + ' ' + tn('outN', list.length) : t('outNone')}</div>` +
    `<div class="mute">${st.active ? t('chNow') + st.active : t('chNone')}</div></div></div>`;
  if (list.length) h += group(t('sFound'), list.map(f => { const b = own[f.go], e = f.easy || f;
    return row({ icon: about(f), tone: f.level === 'critical' ? 'bad' : 'warn', title: esc(L(e.title)), desc: esc(L(e.text)),
      ctl: b ? btn(t(b[0]), b[1], b[2]) : f.row ? btn(esc(L(f.row.act)), 'howto', `data-p="${st.findings.indexOf(f)}"`) : '' }); }).join(''));
  h += group(t('sFix'), row({ icon: plan.length ? 'tweaks' : 'check', tone: plan.length ? '' : 'ok', title: plan.length ? plan.length + ' ' + tn('changesReady', plan.length) : t('sFixNone'),
    desc: plan.length ? t('sFixD') + '.' : '', ctl: plan.length ? btn(t('sFixBtn'), 'plan', '', 'pri') : '' }));
  const on = (S.startup || []).filter(i => i.enabled), extra = on.filter(i => i.advice === 'disable').length;
  h += storageBox();
  h += group(t('sSpace'), recRow(REC[0]) +
    (S.startup ? row({ icon:'startup', title: on.length === 1 ? t('stIn1') : t('stIn').replace('{n}', on.length), desc: extra ? t('stOffer').replace('{n}', extra) : t('stAllFine'),
      value: `<span class="apps">${on.slice(0, 6).map(appIcon).join('')}</span>`, ctl: btn(t('sStartup'), 'go', 'data-to="startup"') }) : ''));
  if (st.info.cpu) h += group(t('thisPC'), systemRows(st.info));
  if ((st.journal || []).some(e => !e.reverted && !e.manual)) h += group('', row({ icon:'history', title: t('sUndo'), desc: t('sUndoD'), ctl: btn(t('sUndo'), 'revertAll') }));
  return h;
};

const myths = () => S.st.tweaks.filter(v => v.myth);
// Things that only explain: always last, grouped by category, and visibly not a setting.
const cats0 = ['gaming','power','system','network','privacy','comfort','services','security'];
const refusedCat = a => /Nagle|IPv6|TCP|DNS|network|Interrupt/i.test(a.title.en) ? 'network' : /service/i.test(a.title.en) ? 'services' : /Defender|Update|mitigation|security|UAC|firewall/i.test(a.title.en) ? 'security' : /timer|core|FPS|game|GPU|HAGS|fullscreen/i.test(a.title.en) ? 'gaming' : /power|parking|C-state/i.test(a.title.en) ? 'power' : 'system';
const mythRow = (id, title, evidence, why) => row({ id, icon:'info', tone:'myth', title: esc(title), desc: esc(why), one: true, value: `<span class="tag ${evidence === 'HARMFUL' ? 'harm' : ''}">${t(evidence === 'HARMFUL' ? 'harmTag' : 'mythTag')}</span>`, more: `<p>${esc(why)}</p>`, label: title });
const mythsOf = c => S.st.refused.map((a, n) => [a, n]).filter(x => refusedCat(x[0]) === c).map(x => mythRow('r' + x[1], L(x[0].title), x[0].evidence, L(x[0].why))).join('');
function mythBlock(parts) {
  const body = parts.filter(p => p[1]).map(p => (p[0] ? `<h3>${p[0]}</h3>` : '') + `<div class="list">${p[1]}</div>`).join('');
  return body ? `<section class="gr myths"><div class="gh"><h2>${t('myths')}</h2></div><p class="gs">${t('mythsSub')}</p>${body}</section>` : '';
}
const mythsFound = () => myths().filter(v => v.status === 'off' || v.status === 'partial');
P.tweaks = () => {
  const found = mythsFound(), tab = S.tab.tweaks;
  const cats = ['gaming','power','system','network','privacy','comfort','services','security'];
  const catName = c => t(c === 'system' ? 'system_' : c);
  let h = head(t('tweaks'), t(tab === 'old' ? 'h_old' : 'h_tweaks'), tab === 'old' && found.length ? btn(t('restoreAll'), 'legacyAll', '', 'pri') : '');
  h += `<div class="bar2">${seg('tab', 'tweaks', tab, [['all', t('tAll')], ['rec', t('tRec')], ['old', t('tOld') + (found.length ? ' · ' + found.length : '')]])}` +
    (tab === 'all' ? menu('cat', S.cat, ['all', ...cats].map(c => [c, c === 'all' ? t('allCats') : catName(c)]), t('category')) : '') + '</div>';
  if (tab === 'old') return h + oldTweaks(found);
  const list = S.st.tweaks.filter(v => !v.myth && (tab === 'rec' ? (S.st.plans[S.profile || 2] || []).includes(v.id) : S.cat === 'all' || v.cat === S.cat));
  if (!list.length) return h + `<div class="list">${empty(t('nothingToDo'), t('nothingToDoD'))}</div>`;
  const fake = v => v.evidence === 'PLACEBO' || v.evidence === 'HARMFUL';
  cats.forEach(c => { const items = list.filter(v => v.cat === c).sort((a, b) => fake(a) - fake(b)); if (items.length) h += group(catName(c), items.map(tweakRow).join('')); });
  if (tab === 'all') h += mythBlock(cats.filter(c => S.cat === 'all' || S.cat === c).map(c => [catName(c), mythsOf(c)]));
  return h;
};
function oldTweaks(found) {
  const clean = myths().filter(v => v.status === 'on');
  let h = found.length ? group(t('lgFound'), found.map(v => row({ id: v.id, title: esc(L(v.title)), desc: esc(L(v.why)), one: true, ctl: btn(t('restoreDefault'), 'applyOne', `data-id="${v.id}"`), more: details(v), label: L(v.title) })).join(''))
    : group('', empty(t('lgNone'), t('lgNoneD')));
  if (clean.length) h += group(t('lgClean'), clean.map(v => row({ lead: tick(), title: esc(L(v.short) || L(v.title)), ctl: v.entryId ? btn(t('undo'), 'revert', `data-e="${v.entryId}"`) : '' })).join(''));
  h += mythBlock(cats0.map(c => [t(c === 'system' ? 'system_' : c), mythsOf(c)]));
  return h;
}

const appIcon = it => /^data:image\/png;base64,[A-Za-z0-9+/=]+$/.test(it.icon || '') ? `<img class="app" src="${it.icon}" alt="">` : `<span class="app none">${esc((it.name || '?').slice(0, 1).toUpperCase())}</span>`;
// no note of our own: say what it actually starts
const stWhat = it => { const m = /([^\\/"]+)\.(exe|lnk)/i.exec(it.command || ''); return !m ? '' : m[2].toLowerCase() === 'lnk' ? t('stFolder') : t('stRuns').replace('{x}', m[1] + '.exe'); };
P.startup = () => {
  if (!S.startup) { load('startup', 'startup'); return head(t('startup'), t('h_startup')) + `<div class="list">${empty('…')}</div>`; }
  const on = S.startup.filter(i => i.enabled).length;
  let h = head(t('startup'), S.startup.length ? `${on} ${tn('stCount', on)}` : t('h_startup'));
  if (!S.startup.length) return h + `<div class="list">${empty(t('stEmpty'))}</div>`;
  const item = (it, n) => { const w = S.work['st:' + it.id], busy = w && w.state === 'busy';
    const lead = appIcon(it);
    let ctl = sw((busy ? w.on : it.enabled) ? 'on' : '', 'stToggle', `data-n="${n}"`, it.admin && !S.st.admin, it.admin && !S.st.admin ? t('needAdminT') : '', it.name);
    if (busy) ctl = ctl.replace('class="sw ', 'class="sw wait ');
    return row({ id: 's' + n, cls: w ? 'work-' + w.state : '', lead, title: esc(it.title || it.name), desc: esc(L(it.note) || stWhat(it)), one: true, value: w ? `<span class="st ${w.state}">${t(w.text)}</span>` : '', ctl,
    more: (L(it.note) ? `<p>${esc(L(it.note))}</p>` : '') + `<p class="meta">${t('cmdLbl')}</p><div class="mono">${esc(it.command)}</div>`, label: it.name }); };
  const bucket = it => it.advice === 'disable' && !it.enabled ? 'off' : it.advice;
  [['disable','stOff'], ['optional','stOpt'], ['keep','stKeep'], ['off','stAlready']].forEach(([a, k]) => {
    const list = S.startup.map((it, n) => [it, n]).filter(x => bucket(x[0]) === a);
    if (list.length) h += group(t(k), list.map(x => item(...x)).join(''));
  });
  return h + `<p class="gf">${t('stSub')}</p>`;
};

const backBtn = () => `<button class="back" data-a="tab" data-k="cleanup" data-v="files">${ico('chev', 16)}${t('cleanup')}</button>`;
P.cleanup = () => {
  const tab = S.tab.cleanup;
  return tab === 'apps' ? appsTab() : tab === 'folders' ? foldersTab() : cleanupHome();
};
const TIERS = [['tierSafe', ['temp_user','temp_win','wu_cache','do_cache','dumps','drivers','winlogs']], ['tierLater', ['browser','apps','thumbs','shaders','steam','launchers']], ['tierCheck', ['installers','recycle']]];
const cleanDis = it => it.bytes <= 0 || (it.admin && !S.st.admin);
const cleanBytes = it => (it.parts || []).length ? it.parts.filter(p => !S.clSkip[p.path]).reduce((a, p) => a + p.bytes, 0) : it.bytes;
function loadClean() {
  load('clean', 'cleanup/scan', null, items => items.forEach(it => { if (S.sel[it.id] === undefined) S.sel[it.id] = TIERS[0][1].includes(it.id) && it.bytes > 0 && (!it.admin || S.st.admin); }), {});
}
const loadDrives = () => load('drives', 'drives');
// whole gigabytes for the disk as a whole: two decimals there are noise
const gb = n => Math.round(n / 1073741824) + ' GB';
const sysDrive = () => (S.drives || []).find(d => d.system) || (S.drives || [])[0];
// one poll loop at a time, like the Folders view
async function loadStorage() {
  if (S.stBusy || !S.clean) return;
  S.stBusy = true;
  const here = () => S.page === 'simple' || (S.page === 'cleanup' && S.tab.cleanup !== 'apps' && S.tab.cleanup !== 'folders');
  try {
    do {
      const all = (S.clean || []).filter(it => !cleanDis(it));
      const parts = all.filter(it => it.id !== 'recycle').flatMap(it => (it.parts || []).map(p => ({ path: p.path, bytes: p.bytes })));
      const bin = all.filter(it => it.id === 'recycle').reduce((a, it) => a + it.bytes, 0);
      const rescan = !!S.stRescan; S.stRescan = false;
      S.storage = await api('storage', { parts, bin, rescan });
      if (here()) render();
      if (S.storage.scanning) await new Promise(r => setTimeout(r, 500));
    } while (S.storage && S.storage.scanning && here());
  } catch (e) { S.storage = { failed:true }; toast(t('err') + ': ' + e.message, true); }
  S.stBusy = false;
}
const SEG = [['clean','c1','lgClean'], ['programs','c2','lgProg'], ['yours','c3','lgYours'], ['windows','c4','lgWin'], ['other','c5','lgOther']];
function driveRow(d) {
  const pct = Math.round((d.size - d.free) / d.size * 100);
  return `<div class="it drv click ${d.free / d.size < .1 ? 'full' : ''}" data-a="fdDrive" data-d="${d.letter}"><span class="ic">${ico('drive')}</span><div class="g"><div class="t">${esc(d.letter)} ${esc(d.label || (d.system ? t('drWin') : ''))}</div></div>` +
    `<span class="meter" role="img" aria-label="${esc(t('drUsed').replace('{x}', pct))}"><i style="width:${pct}%"></i></span><span class="v">${t('clOf').replace('{x}', gb(d.size - d.free)).replace('{y}', gb(d.size))}</span>` +
    `<button class="chev" data-a="fdDrive" data-d="${d.letter}" aria-label="${esc(t('drLook') + ' ' + d.letter)}">${ico('chev')}</button></div>`;
}
// the system disk as one bar, then the other drives
function storageBox() {
  if (!S.drives) loadDrives();
  const d = sysDrive();
  if (!d) return '';
  const st = S.storage, done = st && !st.failed && !st.scanning;
  if (!st && S.clean && !S.stBusy) setTimeout(loadStorage);
  else if (st && st.scanning && !S.stBusy) setTimeout(loadStorage);
  const used = done ? st.used : d.size - d.free, size = done ? st.size : d.size;
  const segs = done ? SEG.filter(([k]) => st[k] > 0) : [];
  const bar = done ? segs.map(([k, c]) => `<i class="${c}" style="width:${Math.max(k === 'clean' ? .8 : .2, st[k] / size * 100)}%"></i>`).join('')
    : `<i class="c3" style="width:${used / size * 100}%"></i>`;
  const amount = n => n < 10 * 1073741824 ? fmtB(n) : gb(n);
  const legend = done ? [...segs.map(([k, c, l]) => [c, l, amount(st[k])]), ['c0', 'lgFree', amount(size - used)]].map(([c, l, v]) => `<span class="${c}">${t(l)} <b>${v}</b></span>`).join('')
    : `<div>${st && st.failed ? '' : t('lgScan') + (st && st.scanned ? ' ' + gb(st.scanned) : '')}</div>`;
  return `<section class="gr"><div class="list"><div class="disk"><div class="h"><b>${esc(d.letter)} ${esc(d.label || t('drWin'))}</b><span>${t('clOf').replace('{x}', gb(used)).replace('{y}', gb(size))}</span></div>` +
    `<div class="stack">${bar}</div><div class="legend">${legend}</div></div>` + (S.drives || []).filter(x => x !== d).map(driveRow).join('') + '</div></section>';
}

// recommendations: what can go, grouped by what it costs to lose it
const REC = [
  { k:'rTemp', icon:'trash', ids:['temp_user','temp_win','wu_cache','do_cache','dumps','drivers','winlogs'], quick:true },
  { k:'rBin', icon:'trash', ids:['recycle'] },
  { k:'rInst', icon:'down', ids:['installers'] },
  { k:'rGfx', icon:'cache', ids:['shaders','thumbs'] },
  { k:'rCache', icon:'cache', ids:['browser','apps','steam','launchers'] },
];
const recItems = r => r.ids.map(id => (S.clean || []).find(it => it.id === id)).filter(it => it && it.bytes > 0);
const recSize = r => { const items = recItems(r), ready = items.filter(it => !cleanDis(it)); return (ready.length ? ready : items).reduce((a, it) => a + cleanBytes(it), 0); };
function recRow(r, main) {
  if (!S.clean) return r.quick ? row({ icon: r.icon, title: t(r.k), desc: t('clScan') }) : '';
  const items = recItems(r);
  if (!items.length) return '';
  const ready = items.filter(it => !cleanDis(it)), size = recSize(r);
  const locked = items.some(it => it.admin && !S.st.admin);
  return row({ icon: r.icon, title: t(r.k), desc: t(r.k + 'D') + (locked ? ' · ' + t('needAdminT') : ''), value: fmtB(size),
    ctl: btn(t(r.quick ? 'rClean' : r.k === 'rBin' ? 'clEmpty' : 'rReview'), r.quick ? 'clQuick' : 'clOpen', `data-k="${r.k}"`, main ? 'pri' : '', !ready.length) });
}
function cleanupHome() {
  if (!S.progs) load('progs', 'programs');
  if (!S.clean) loadClean();
  const h = head(t('cleanup'), '', btn(t('clRescan'), 'clRescan', '', '', !S.clean)) + storageBox();
  const top = S.clean ? REC.filter(r => recItems(r).some(it => !cleanDis(it))).sort((a, b) => recSize(b) - recSize(a))[0] : null;
  const recs = S.clean ? REC.map(r => recRow(r, r === top)).join('') : '';
  const rec = group(t('clRec'), S.clean ? recs || empty(t('rNone')) : `<div class="disk"><div class="bar ind"><i></i></div><div class="d mute small">${t('clScan')}</div></div>`);
  const st = S.storage, total = st && !st.failed && !st.scanning ? st.programs : 0;
  const go = (icon, title, desc, v, value) => row({ icon, title, desc, value, attrs: `data-a="tab" data-k="cleanup" data-v="${v}"`,
    ctl: `<button class="chev" data-a="tab" data-k="cleanup" data-v="${v}" aria-label="${esc(title)}">${ico('chev')}</button>` });
  return h + rec + group(t('clBrowse'), go('appsIcon', t('programs'), t('brProg'), 'apps', total ? gb(total) : '') + go('folder', t('folders'), t('brDir'), 'folders', ''));
}
// Review: the person ticks what goes, sees every folder, then presses once
function drawReview() {
  const r = REC.find(x => x.k === S.review), items = recItems(r);
  const list = items.filter(it => S.sel[it.id] && !cleanDis(it) && cleanBytes(it) > 0), total = list.reduce((a, it) => a + cleanBytes(it), 0);
  if (S.review === 'rBin' && items.length && !cleanDis(items[0])) { // one thing to delete: a plain confirmation, no ticks
    const size = fmtB(cleanBytes(items[0]));
    S.sel[items[0].id] = true;
    return modal(`<header><h3>${t('emptyQ')}</h3></header><div class="body"><p>${t('emptyD').replace('{x}', size)}</p></div><footer>${btn(t('cancel'), 'closeModal')}${btn(t('emptyGo').replace('{x}', size), 'clReviewed', '', 'danger')}</footer>`);
  }
  modal(`<header><h3>${t(r.k)}</h3><div class="mute">${t(r.k + 'D')}</div></header><div class="body">` + items.map(it => {
    const dis = cleanDis(it);
    return `<label class="li"><input type="checkbox" class="ck" data-c="clSel" data-id="${it.id}" ${S.sel[it.id] && !dis ? 'checked' : ''} ${dis ? 'disabled' : ''}><div class="g" style="flex:1"><b>${esc(L(it.title))}</b><div class="small mute">${esc(L(it.desc).replace(/\.$/, ''))} · ${t(it.id === 'installers' ? 'clToBin' : 'clPermanent')}${it.admin && !S.st.admin ? ' · ' + t('needAdminT') : ''}</div></div><b>${fmtB(cleanBytes(it))}</b></label>` +
      (it.parts || []).map(p => `<label class="li"><input type="checkbox" class="ck" data-c="clPart" data-p="${esc(p.path)}" ${S.clSkip[p.path] ? '' : 'checked'} ${dis ? 'disabled' : ''}><span class="mono" style="flex:1">${esc(p.path)}</span><span class="small mute">${fmtB(p.bytes)}</span></label>`).join('');
  }).join('') + `</div><footer>${btn(t('cancel'), 'closeModal')}${btn(total ? `${t('clVerb')} ${fmtB(total)}` : t('clVerb'), 'clReviewed', '', 'pri', !total)}</footer>`);
}
async function runClean(list) {
  const skip = Object.keys(S.clSkip).filter(k => S.clSkip[k]);
  let freed = 0, moved = 0;
  try {
    await steps(t('clNow'), list.map(it => ({ id: it.id, name: L(it.title) })), async x => {
      const r = await api('cleanup/run', { ids: [x.id], skip });
      const b = r.reduce((a, y) => a + y.bytes, 0);
      if (x.id === 'installers') moved += b; else freed += b;
      return { ok: true, note: fmtB(b) };
    });
    $('stpFoot').innerHTML = `<span class="g">${freed ? `<b>${fmtB(freed)}</b> ${t('clFreed')}` : ''}${moved ? ` <b>${fmtB(moved)}</b> ${t('clMoved')}` : ''}</span>${btn(t('close'), 'closeModal', '', 'pri')}`;
  } catch (e) { closeModal(); toast(t('err') + ': ' + e.message, true); }
  S.clean = null; S.sel = {}; S.storage = null; S.stRescan = true; await refresh().catch(() => {});
}
const FOLDER_NOTE = { windows:'fnWindows', programs:'fnPrograms', appdata:'fnAppData', users:'fnUsers', yours:'fnYours', bin:'fnBin', restore:'fnRestore' };
// one poll loop at a time; it redraws only while the Folders tab is on screen
async function loadFolders(rescan) {
  if (S.dirBusy) { S.dirAgain = { rescan: rescan || (S.dirAgain || {}).rescan }; return; }
  S.dirBusy = true;
  const here = () => S.page === 'cleanup' && S.tab.cleanup === 'folders';
  try {
    do {
      const drive = S.dirDrive || '';
      const v = await api('folders', { drive, path: S.dirPath || '', rescan });
      rescan = false;
      if (drive !== (S.dirDrive || '')) break; // another drive was picked meanwhile
      S.dir = v;
      const p = document.getElementById('fdp'); // keep the running bar, change only the number
      if (v.scanning && p) p.textContent = scanText(v);
      else if (here()) render();
      if (v.scanning) await new Promise(r => setTimeout(r, 400));
    } while (S.dir && S.dir.scanning && here());
  } catch (e) { toast(t('err') + ': ' + e.message, true); }
  S.dirBusy = false;
  const again = S.dirAgain;
  S.dirAgain = null;
  if (again) loadFolders(again.rescan);
}
const scanText = d => t('fdScan') + (d && d.files ? ' · ' + fmtB(d.bytes) : '');
function foldersTab() {
  if (!S.drives) loadDrives();
  const list = S.drives || [], cur = S.dirDrive || (list.find(x => x.system) || {}).letter;
  const pick = list.length > 1 ? `<div class="bar2">${seg('fdDrive', 'd', cur, list.map(x => [x.letter, esc(x.letter + ' ' + (x.label || (x.system ? t('drWin') : '')))]))}</div>` : '';
  const d = S.dir, h0 = a => backBtn() + head(t('folders'), t('fdSub'), a) + pick;
  if (!d || d.scanning) {
    if (!S.dirBusy) setTimeout(loadFolders);
    return h0('') + `<div class="scan"><div class="bar ind"><i></i></div><p id="fdp">${scanText(d)}</p></div>`;
  }
  const parts = d.path.slice(d.root.length).split(/[\\/]/).filter(Boolean), sep = d.root.slice(-1);
  const crumb = (label, path, last) => last ? `<b>${esc(label)}</b>` : `<button class="crumb" data-a="fdGo" data-p="${esc(path)}">${esc(label)}</button>`;
  const trail = [crumb(d.root.length <= 3 ? d.root.slice(0, 2) : (cur || d.root), d.root, !parts.length), ...parts.map((p, i) => crumb(p, d.root.replace(/[\\/]$/, '') + sep + parts.slice(0, i + 1).join(sep), i === parts.length - 1))];
  const max = Math.max(1, ...d.rows.map(r => r.bytes)), all = S.dirAll === d.path;
  const small = d.rows.filter((r, i) => i >= 6 && r.bytes < d.bytes / 100), shown = all ? d.rows : d.rows.filter(r => !small.includes(r));
  const rows = shown.map(r => `<div class="it dir hv ${r.kids ? 'click' : ''}" ${r.kids ? `data-a="fdGo" data-p="${esc(r.path)}"` : ''}>${r.kids ? `<button class="g nm" data-a="fdGo" data-p="${esc(r.path)}">` : '<div class="g nm">'}<span class="t">${esc(r.name)}</span>${FOLDER_NOTE[r.note] ? `<span class="d">${t(FOLDER_NOTE[r.note])}</span>` : ''}<span class="share"><i style="width:${Math.max(1, r.bytes / max * 100)}%"></i></span>${r.kids ? '</button>' : '</div>'}<span class="v">${fmtB(r.bytes)}</span>${btn(t('fdOpen'), 'fdOpen', `data-p="${esc(r.path)}" aria-label="${esc(t('fdOpen') + ' ' + r.name)}"`, 'hb')}<span class="chev">${r.kids ? ico('chev') : ''}</span></div>`).join('');
  const own = d.ownN ? row({ title: t('fdOwn').replace('{n}', d.ownN.toLocaleString('en-US')), value: fmtB(d.own), cls: 'hv', ctl: btn(t('fdOpen'), 'fdOpen', `data-p="${esc(d.path)}"`, 'hb') }) : '';
  const drv = list.find(x => x.letter === cur), used = !parts.length && drv ? drv.size - drv.free : 0, gap = used - d.bytes;
  const unmeasured = used && gap > drv.size / 100 ? row({ title: t('unm'), desc: t('unmD'), value: fmtB(gap) }) : '';
  const more = !all && small.length ? row({ title: t(small.length === 1 ? 'fdMore1' : 'fdMore').replace('{n}', small.length), value: fmtB(small.reduce((a, r) => a + r.bytes, 0)), attrs: 'data-a="fdAll"' }) : '';
  return h0(btn(t('clRescan'), 'fdRescan')) + `<div class="crumbs">${trail.join('<span class="mute">›</span>')}<span class="g"></span><b>${fmtB(unmeasured ? used : d.bytes)}</b></div>` +
    group('', rows + more + own + unmeasured || empty(t('fdEmpty')), { note: t('fdNote') + (d.denied ? ' ' + t(d.denied === 1 ? 'fdDenied1' : 'fdDenied').replace('{n}', d.denied) : '') });
}
const year = s => /^\d{8}$/.test(s) ? `${s.slice(6, 8)}/${s.slice(4, 6)}/${s.slice(0, 4)}` : '';
function prRows() {
  const all = S.progs, q = (S.prQ || '').trim().toLowerCase();
  const found = all.map((p, i) => [p, i]).filter(([p]) => !q || (p.name + ' ' + p.publisher).toLowerCase().includes(q));
  const list = S.progsAll || q ? found : found.slice(0, 12);
  if (!list.length) return empty(all.length ? t('prNoMatch') : t('prNone'));
  return list.map(([p, i]) => row({ lead: `<span class="ic">${appIcon(p)}</span>`, title: esc(p.name), desc: esc([p.publisher, p.drive, year(p.installed), p.measured ? t('prMeasured') : ''].filter(Boolean).join(' · ')), one: true,
    value: p.bytes ? fmtB(p.bytes) : t('prUnknown'), cls: 'hv', ctl: btn(t('prRemove'), 'prRun', `data-n="${i}"`, 'hb') })).join('') +
    (!q && found.length > list.length ? row({ title: t('prMore').replace('{n}', found.length), attrs: 'data-a="prAll"' }) : '');
}
function appsTab() {
  const h0 = a => backBtn() + head(t('programs'), '', a);
  if (!S.progs) { load('progs', 'programs'); return h0('') + `<div class="scan"><div class="bar ind"><i></i></div></div>`; }
  if (!S.apps) load('apps', 'apps', null, list => list.forEach(a => { if (S.appSel[a.full] === undefined) S.appSel[a.full] = false; }));
  let h = h0(btn(t('clRescan'), 'prRescan'));
  h += `<div class="bar2"><input class="field wide" type="search" data-a="prQ" data-c="prQ" placeholder="${esc(t('prQ'))}" aria-label="${esc(t('prQ'))}" value="${esc(S.prQ || '')}"></div>`;
  h += `<section class="gr"><div class="list" id="prList">${prRows()}</div></section>`;
  if (S.apps && S.apps.length) {
    const n = S.apps.filter(a => S.appSel[a.full]).length;
    h += group(t('prBuiltin'), S.apps.map(a => row({ pick: `<input type="checkbox" class="ck" data-c="apSel" data-id="${esc(a.full)}" aria-label="${esc(L(a.title))}" ${S.appSel[a.full] ? 'checked' : ''}>`, title: esc(L(a.title)), desc: esc(L(a.note)), one: true })).join(''),
      { action: btn(n ? `${t('apVerb')} ${n} ${tn('appN', n)}` : t('apRemove'), 'apRun', '', 'pri', !n), note: t('apSub') });
  }
  return h;
}

P.network = () => {
  const n = S.net;
  const h0 = a => head(t('network'), t('h_net'), a);
  if (!n) { load('net', 'net'); return h0('') + `<div class="list">${empty('…')}</div>`; }
  const ads = n.info.adapters || [], act = ads.find(a => a.status === 'Up' && (a.gateway || []).length);
  let h = h0(btn(t(S.ping ? 'ntAgain' : 'ntTest'), 'ntTest', '', S.ping ? '' : 'pri'));
  const finds = n.findings || [];
  if (finds.length) h += group(t('needsAttention'), finds.map(f => row({ icon: f.level === 'good' ? 'check' : 'alert', tone: f.level === 'critical' ? 'bad' : f.level === 'warn' ? 'warn' : '', title: esc(L(f.title)), desc: esc(L(f.text)) })).join(''));

  h += group(t('ntAdapters'), ads.length ? ads.map((a, i) => {
    const up = a.status === 'Up', kv = (k, v) => `<tr><td>${k}</td><td>${v}</td></tr>`;
    return row({ id: 'n' + i, icon: a.wifi ? 'network' : 'cable', tone: a === act ? 'ok' : '', title: esc(a.name), desc: esc(a.desc), one: true, value: a === act ? t('ntActive') : up ? (a.mbps ? a.mbps + ' ' + t('ntMbps') : '—') : t('ntDown'), label: a.name,
      more: `<table class="kv">` + kv(t(a.wifi ? 'ntWifi' : 'ntWired'), a.mbps ? a.mbps + ' ' + t('ntMbps') : '—') +
        (up ? kv('IPv4', esc((a.ipv4 || []).join(', ') || '—')) + kv(t('ntGw'), esc((a.gateway || []).join(', ') || '—')) + kv('DNS', esc((a.dns || []).join(', ') || '—') + ' · ' + t(a.static ? 'ntStatic' : 'ntDhcp')) : '') + '</table>' });
  }).join('') : empty(t('ntNoAdapter')));

  if (S.ping) {
    const r0 = S.ping[0], hints = [];
    if (r0 && L(r0.label) === t('ntGw') && r0.avg > 3 && act && !act.wifi) hints.push('ntHintRouter');
    else if (r0 && r0.avg > 3 && r0.target === ((act || {}).gateway || [])[0]) hints.push('ntHintRouter');
    if (S.ping.some(r => r.jitter > 5)) hints.push('ntHintJit');
    const lossy = S.ping.filter(r => r.lost > 0 && r.lost < r.sent).length;
    if (lossy) hints.push(lossy > 1 ? 'ntHintLoss' : 'ntHintOne');
    h += group(t('ntPing'), `<table><tr><th>${t('ntTarget')}</th><th class="num">${t('ntAvg')}</th><th class="num">${t('ntJit')}</th><th class="num">${t('ntMinMax')}</th><th class="num">${t('ntLoss')}</th></tr>` +
      S.ping.map(r => { const dead = r.lost === r.sent; return `<tr><td><b>${esc(L(r.label))}</b><div class="mono">${esc(r.target)}</div></td>` +
        (dead ? `<td class="num down" colspan="4">${t('ntFail')}</td>` : `<td class="num">${dec(r.avg)}</td><td class="num ${r.jitter > 5 ? 'down' : ''}">${dec(r.jitter)}</td><td class="num mute">${dec(r.min)} / ${dec(r.max)}</td><td class="num ${r.lost ? 'down' : 'mute'}">${Math.round(r.lost / r.sent * 100)}%</td>`) + '</tr>'; }).join('') + '</table>',
      { note: (hints.length ? hints : ['ntHintOK']).map(k => t(k)).join(' ') });
  } else h += group(t('ntPing'), row({ title: t('ntNot'), desc: t('ntPingD') }));

  const prov = Object.fromEntries((n.providers || []).map(p => [p.id, p]));
  const auto = act && act.static ? btn(t('ntAuto'), 'ntSetDns', 'data-p="auto"', '', !S.st.admin) : '';
  if (S.dnsb) {
    h += group(t('ntDNSb'), `<table><tr><th>DNS</th><th class="num">${t('ntMedian')}</th><th></th></tr>` + S.dnsb.map((r, i) => {
      const p = prov[r.id], cur = act && (act.dns || [])[0] === r.server;
      return `<tr><td><b>${esc(r.name)}</b>${i === 0 && r.median ? ` <span class="up small">${t('ntBest')}</span>` : ''}<div class="small mute">${esc(r.server)}${p ? ' · ' + esc(L(p.note)) : ''}</div></td>` +
        `<td class="num ${r.median ? '' : 'down'}">${r.median ? dec(r.median) : t('ntFail')}${r.failed && r.median ? ` <span class="small mute">(${r.failed}×)</span>` : ''}</td>` +
        `<td class="num">${cur ? `<span class="mute">${t('ntCurrent')}</span>` : p && act ? btn(t('ntUse'), 'ntSetDns', `data-p="${r.id}" ${S.st.admin ? '' : `title="${esc(t('needAdminT'))}"`}`, '', !S.st.admin) : ''}</td></tr>`;
    }).join('') + '</table>', { note: t('ntDNSbD'), action: auto });
  } else h += group(t('ntDNSb'), row({ title: t('ntNot'), desc: t('ntDNSbD') }), { action: auto });

  const tw = S.st.tweaks.filter(v => !v.myth && v.cat === 'network');
  if (tw.length) h += group(t('ntTweaks'), tw.map(tweakRow).join(''));
  h += group(t('tools'), row({ title: t('ntFlush'), ctl: btn(t('run'), 'ntFlush') }) + row({ title: t('ntOpen'), ctl: btn(t('lbOpen'), 'openT', 'data-w="network"') }));
  const my = myths().filter(v => /nagle|qos|autotuning|net_throttle/.test(v.id));
  const no = S.st.refused.filter(a => /Nagle|IPv6|Interrupt/.test(a.title.en));
  h += mythBlock([['', my.map(v => mythRow('m' + v.id, L(v.short) || L(v.title), v.evidence, L(v.why))).join('') + no.map((a, i) => mythRow('x' + i, L(a.title), a.evidence, L(a.why))).join('')]]);
  return h;
};

P.games = () => {
  const c = S.cs2;
  const h0 = a => head(t('games'), t('h_games'), a);
  if (!c) { load('cs2', 'cs2'); return h0('') + `<div class="list">${empty('…')}</div>`; }
  if (!c.found) return h0('') + group('Counter-Strike 2', empty(t('csNotFound'), t('csNotFoundD')), { note: t('gamesAll') });
  const vBad = (c.video || []).filter(r => !r.ok).length, lBad = c.launchKnown && c.launch !== c.launchWant, cBad = !(c.cfgInstalled && c.cfgCurrent);
  const any = (vBad && S.cs.video) || (lBad && S.cs.launch) || (cBad && S.cs.autoexec);
  let h = h0(btn(t('csApply'), 'csApply', '', 'pri', !any || c.gameRunning));
  if (c.gameRunning || c.steamRunning) h += group('', row({ icon:'alert', tone:'warn', title: t(c.gameRunning ? 'csGameRun' : 'csSteamRun') }));
  const lead = (bad, k) => bad ? { pick: `<input type="checkbox" class="ck" data-c="csSel" data-id="${k}" ${S.cs[k] ? 'checked' : ''}>` } : { lead: tick() };
  const video = (c.video || []).length ? `<table class="kv"><tr><th>${t('setting')}</th><th>${t('current')}</th><th>${t('target')}</th></tr>` + c.video.map(r =>
    `<tr><td>${esc(L(r.label))}<div>${esc(L(r.why))}</div></td><td class="${r.ok ? 'yes' : 'no'}">${esc(r.current)}</td><td>${r.ok ? '—' : esc(r.want)}</td></tr>`).join('') + '</table>' : `<p>${t('csNoVideo')}</p>`;
  const flags = (c.flags || []).filter(f => f.verdict !== 'keep').reduce((g, f) => { const s = g.find(x => x.verdict === f.verdict && L(x.why) === L(f.why)); if (s) s.flag += ' · ' + f.flag; else g.push({ ...f }); return g; }, []);
  const launch = `<p class="meta">${t('csLaunchCur')}</p><pre>${esc(c.launch || t('csLaunchEmpty'))}</pre>` + (lBad ? `<p class="meta">${t('csLaunchNew')}</p><pre>${esc(c.launchWant || t('csLaunchEmpty'))}</pre>` : '') +
    flags.map(f => `<p><span class="mono">${esc(f.flag)}</span> — ${t(f.verdict)}. <span class="mute">${esc(L(f.why))}</span></p>`).join('');
  h += group('Counter-Strike 2',
    row({ id:'gv', ...lead(vBad, 'video'), title: t('csVideo'), value: vBad ? `<span class="tw">${vBad} ${tn('toChange', vBad)}</span>` : t('csOK'), more: video, label: t('csVideo') }) +
    row({ id:'gl', ...lead(lBad, 'launch'), title: t('csLaunch'), value: lBad ? `<span class="tw">${t('csClean')}</span>` : t('csOK'), more: launch, label: t('csLaunch') }) +
    row({ id:'gc', ...lead(cBad, 'autoexec'), title: t('csCfg'), value: cBad ? `<span class="tw">${t('csNotSet')}</span>` : t('csOK'), more: `<p>${cBad ? t('csCfgD') : t('csCfgOn')}</p><pre>${esc(c.cfgText)}</pre>`, label: t('csCfg') }) +
    row({ title: t('csRestore'), desc: `${t('backups')}: ${c.backups}`, ctl: btn(t('undoDo'), 'csRestore', '', '', !c.backups) }), { note: t('csTick') + ' ' + t('csSub') });
  const k = c.core0;
  if (k) {
    const state = k.supported && k.foreign ? t('c0Foreign') : k.supported && k.enabled ? t(k.active ? 'c0Active' : 'c0Wait') : !k.supported ? esc(L(k.reason)) : '';
    h += group(t('experiment'), row({ id:'g0', title: t('c0Title').replace(/^[^:]+:\s*/, ''), desc: state || t('c0Short') + ' ' + t('c0Now'),
      ctl: btn(t(k.enabled ? 'exOff' : 'exOn'), 'c0Toggle', '', '', !(k.supported || k.enabled)),
      more: `<p>${t('c0Desc')}</p>` + (k.supported ? `<p class="mute">${t('c0Skips')}: ${esc(k.skips)} · ${t('c0Left')} ${k.left}</p>` : '') + `<p>${t('c0How')}</p><p class="meta">${t('c0Scope')}</p>`, label: t('c0Title') }));
  }
  const isMyth = a => a.evidence === 'PLACEBO' || a.evidence === 'HARMFUL';
  h += group(t('csDriver'), c.driver.filter(a => !isMyth(a)).map((a, i) => row({ id:'gd' + i, title: esc(L(a.title)), value: t(a.evidence), more: `<p>${esc(L(a.why))}</p>`, label: L(a.title) })).join(''), { note: t('gamesAll') });
  h += mythBlock([['', c.driver.filter(isMyth).map((a, i) => mythRow('gm' + i, L(a.title), a.evidence, L(a.why))).join('')]]);
  return h;
};

const pctCell = (v, measured) => !measured ? '<td class="num mute">—</td>' : `<td class="num ${Math.abs(v) < 2 ? 'mute' : v > 0 ? 'up' : 'down'}">${v > 0 ? '+' : v < 0 ? '−' : ''}${dec(Math.abs(v).toFixed(1))}%</td>`;
function refTab(tabs) {
  const h0 = head(t('measure'), t('h_ref')) + tabs;
  const d = S.lab;
  if (!d) { load('lab', 'lab'); return h0 + `<div class="list">${empty('…')}</div>`; }
  const sign = v => (v > 0 ? '+' : '') + dec(v.toFixed(1)) + '%';
  let h = h0 + `<div class="sum"><span class="ic ok">${ico('measure', 24)}</span><div class="g"><div class="n">${t('lbOther')}: ${sign(d.total[1])} P1</div><div class="mute">${t('lbTotal')} · ${t('avg')} ${sign(d.total[0])} · P0.1 ${sign(d.total[2])}</div><div class="mute small">${esc(d.rig)}. ${t('lbNoPromise')}</div></div>` +
    seg('labAll', '', S.labAll ? '1' : '', [['', t('lbHere')], ['1', t('lbAll')]]) + '</div>';
  h += group('', row({ id:'lm', title: t('lbMethod'), more: `<p>${t('lbSub')}</p><p>${t('lbMethodD')}</p><p class="meta">${t('lbRig')}: ${esc(d.rig)}</p>`, label: t('lbMethod') }) +
    row({ id:'lf', title: t('lbFake'), more: `<p>${t('lbFakeD')}</p><p class="meta">${t('lbSrc')}: <span class="mono">${esc(d.source)}</span><br>${t('lbVideo')}: <span class="mono">${esc(d.video)}</span></p>`, label: t('lbFake') }));
  const order = { gain:0, mixed:1, harm:2, none:3 }, tone = { gain:'up', harm:'down', mixed:'tw', none:'mute' };
  ['windows','hardware','bios','amd'].forEach(g => {
    const items = d.items.filter(it => it.group === g && (S.labAll || it.applies)).sort((a, b) => order[a.verdict] - order[b.verdict] || b.p1 - a.p1);
    if (!items.length) return;
    h += group(t('lbG_' + g), `<table><tr><th>${t('lbChange')}</th><th class="num">${t('avg')}</th><th class="num">P1</th><th class="num">P0.1</th></tr>` + items.map(it => {
      const open = S.open['l' + it.id];
      const sub = [`<span class="${tone[it.verdict]}">${t('v_' + it.verdict)}</span>`, it.applies ? (it.how !== 'none' ? t('how_' + it.how) : '') : esc(L(it.na)), it.status ? esc(L(it.statusT)) : '', it.measured ? '' : t('lbNoData')].filter(Boolean).join(' · ');
      return `<tr class="click" data-a="open" data-id="l${it.id}" tabindex="0" aria-expanded="${!!open}"><td><b>${esc(L(it.title))}</b><div class="small mute">${sub}</div>` +
        (open ? `<div class="small" style="margin-top:8px">${esc(L(it.note))}</div>` + (it.go && it.applies ? `<div style="margin-top:8px">${btn(t('lbOpen'), 'go', `data-to="${it.go}"`)}</div>` : '') : '') +
        `</td>${pctCell(it.avg, it.measured)}${pctCell(it.p1, it.measured)}${pctCell(it.p01, it.measured)}</tr>`;
    }).join('') + '</table>');
  });
  return h;
}

// metric: [key, label, getter, lowerIsBetter (null = informational), noise %]
const METRICS = [
  ['m_timer', s => s.timerMs, true, 1], ['m_sleep', s => s.sleepP50, true, 8, s => s.sleepP50 + ' / ' + s.sleepP99],
  ['m_cpu', s => s.cpuMs, true, 2], ['m_mem', s => s.memGBs, false, 4], ['m_busy', s => s.busyPct, true, 25],
  ['m_dpc', s => +(s.dpcPct + s.intrPct).toFixed(3), true, 25], ['m_procs', s => s.procs, true, 3], ['m_ram', s => s.memUsedMB, true, 4],
  ['m_boot', s => s.bootMs ? +(s.bootMs / 1000).toFixed(1) : 0, true, 8], ['m_tw', s => s.applied, null, 0],
];
function deltaCell(a, b, lower, noise, quiet) {
  if (lower === null || !a || !b) return '<td class="num mute">—</td>';
  const p = (b - a) / a * 100;
  if (Math.abs(p) <= noise) return `<td class="num mute">${p >= 0 ? '+' : ''}${dec(p.toFixed(1))}% · ${t('noise')}</td>`;
  if (quiet) return `<td class="num mute">${p >= 0 ? '+' : ''}${dec(p.toFixed(1))}%</td>`;
  const good = lower ? p < 0 : p > 0;
  return `<td class="num ${good ? 'up' : 'down'}">${p >= 0 ? '+' : ''}${dec(p.toFixed(1))}% · ${t(good ? 'better' : 'worse')}</td>`;
}
P.measure = () => {
  const tab = S.tab.measure;
  const tabs = `<div class="bar2">${seg('tab', 'measure', tab, [['snap', 'Before and after'], ['frames', t('mFrames')], ['ref', t('lab')]])}</div>`;
  if (tab === 'ref') return refTab(tabs);
  const h0 = a => head(t('measure'), t(tab === 'snap' ? 'h_measure' : 'h_frames'), a) + tabs;
  const b = S.bench;
  if (!b) { load('bench', 'bench'); return h0('') + `<div class="list">${empty('…')}</div>`; }
  return tab === 'snap' ? snapTab(h0, b) : framesTab(h0, b);
};
// before = the newest snapshot labelled "before"; after = the newest "after" taken later.
function snapPair(b) {
  const s = b.snapshots, last = l => s.map(x => x.label).lastIndexOf(l);
  const i = last('before'), j = last('after');
  return [i < 0 ? null : s[i], i >= 0 && j > i ? s[j] : null];
}
const PLAIN = { m_timer:'Timer precision', m_sleep:'Timing accuracy', m_cpu:'Processor speed', m_mem:'Memory speed', m_busy:'Processor load at rest', m_dpc:'Time spent serving drivers', m_procs:'Running processes', m_ram:'Memory in use', m_boot:'Start-up time' };
const UNIT = { m_timer:' ms', m_sleep:' ms', m_cpu:' ms', m_mem:' GB/s', m_busy:'%', m_dpc:'%', m_ram:' MB', m_boot:' s' };
const withUnit = (k, v) => v + (UNIT[k] || '');
function snapTab(h0, b) {
  const [A, B] = snapPair(b);
  const step = (n, state, title, text, ctl) => `<div class="step ${state}"><i>${state === 'ok' ? ico('check', 16) : n}</i><div class="g"><b>${title}</b><p>${text}</p></div>${ctl}</div>`;
  let h = h0(A ? btn(t('stepRestart'), 'bnReset') : '');
  const moved = !!A && (S.st.journal || []).some(e => new Date(e.time) > new Date(A.time));
  h += `<div class="steps">` +
    step(1, A ? 'ok' : 'now', t('stepA'), A ? fmtT(A.time) : t('stepAD'), A ? '' : btn(t('stepTake'), 'bnTake', 'data-l="before"', 'pri')) +
    step(2, (B ? (S.st.journal || []).some(e => new Date(e.time) > new Date(A.time) && new Date(e.time) <= new Date(B.time)) || B.applied !== A.applied : moved) ? 'ok' : A && !B ? 'now' : '', t('stepB'), t('stepBD'), A && !B ? btn(t('stepOpen'), 'go', 'data-to="tweaks"', moved ? '' : 'pri') : '') +
    step(3, B ? 'ok' : '', t('stepC'), B ? fmtT(B.time) : A ? t('stepCD') : t('stepNeed'), A ? btn(t(B ? 'stepRedo' : 'stepTake'), 'bnTake', 'data-l="after"', !B && moved ? 'pri' : '') : '') + '</div>';
  if (!A) return h;
  if (!B) return h + group(t('mFirst'), METRICS.filter(m => m[2] !== null && m[1](A)).map(([k, get]) => row({ title: PLAIN[k], value: withUnit(k, get(A)) })).join(''), { note: t('mFirstD') });
  const diff = [];
  METRICS.forEach(([k, get, lower, noise]) => {
    const a = get(A), c = get(B);
    if (lower === null || !a || !c) return;
    const p = (c - a) / a * 100;
    if (Math.abs(p) > noise) diff.push({ k, a, c, p, noise, good: lower ? p < 0 : p > 0 });
  });
  // startup and other journaled changes between the two runs count too, not only tweaks
  const changed = Math.max(Math.abs((B.applied || 0) - (A.applied || 0)), (S.st.journal || []).filter(e => new Date(e.time) > new Date(A.time) && new Date(e.time) <= new Date(B.time)).length);
  h += group(t('resTitle'), diff.length ? diff.sort((x, y) => Math.abs(y.p) - Math.abs(x.p)).map(d => row({ title: PLAIN[d.k], desc: `${t('resWas')} ${withUnit(d.k, d.a)} · ${t('resNowV')} ${withUnit(d.k, d.c)} · ${t('mSwing').replace('{n}', d.noise)}`,
    value: changed ? `<span class="res ${d.good ? 'up' : 'down'}">${Math.abs(d.p).toFixed(0)}% ${t(d.good ? 'resBetter' : 'resWorse')}</span>` : `<span class="res mute">${d.p > 0 ? '+' : ''}${d.p.toFixed(0)}%</span>` })).join('') : empty(t('resNone')),
    { note: (changed ? t('resChanges') + ' ' + changed + '.' : t('resNoChanges')) + ' ' + t('mOnce') });
  h += group('', row({ id:'mall', title: t('resAll'), more: `<table><tr><th>${t('metric')}</th><th class="num">${t('resWas')}</th><th class="num">${t('resNowV')}</th><th class="num">${t('delta')}</th></tr>` +
    METRICS.map(([k, get, lower, noise, show]) => `<tr><td>${t(k)}</td><td class="num">${show ? show(A) : get(A)}</td><td class="num">${show ? show(B) : get(B)}</td>${deltaCell(get(A), get(B), lower, noise, !changed)}</tr>`).join('') + '</table>', label: t('resAll') }));
  return h;
}
function framesTab(h0, b) {
  const load_ = btn(t('bnImport'), 'bnPickFile', '', 'pri');
  let h = h0(b.runs.length ? load_ : '') + `<input type="file" id="bnFile" accept=".json,.csv,.txt" multiple hidden>`;
  if (!b.runs.length) return h + group('', empty(t('bnNoRuns'), t('bnFramesD'), load_));
  const base = b.runs[0], p1 = r => r.p1 || (r.p99ms ? +(1000 / r.p99ms).toFixed(1) : 0);
  const d = (v, r) => r === base || !isFinite(v) ? '' : `<div class="${v > 0 ? 'up' : v < 0 ? 'down' : 'mute'} small">${v > 0 ? '+' : ''}${dec(v.toFixed(1))}%</div>`;
  h += group(t('bnFrames'), `<table><tr><th>${t('name')}</th><th class="num">${t('avg')}</th><th class="num">${t('mP1')}</th><th class="num">${t('mP01')}</th><th class="num">${t('low1')}</th><th></th></tr>` +
    b.runs.map(r => `<tr><td>${esc(r.label)}<div class="small mute">${fmtT(r.time)} · ${r.frames} ${t('frames').toLowerCase()}</div></td><td class="num">${dec(r.avgFps)}${d((r.avgFps - base.avgFps) / base.avgFps * 100, r)}</td><td class="num">${dec(p1(r))}${d((p1(r) - p1(base)) / p1(base) * 100, r)}</td><td class="num">${dec(r.p01 || '—')}${r.p01 && base.p01 ? d((r.p01 - base.p01) / base.p01 * 100, r) : ''}</td><td class="num">${dec(r.low1)}${d((r.low1 - base.low1) / base.low1 * 100, r)}</td><td class="num">${btn(t('del'), 'bnDel', `data-id="${r.id}"`, 'danger')}</td></tr>`).join('') + '</table>', { note: t('bnFramesD') });
  const ss = b.series || [];
  if (ss.length > 1) {
    const A = ss.find(x => x.name === S.sA) || ss[0], B = ss.find(x => x.name === S.sB) || ss[ss.length - 1];
    const pick = (k, cur) => menu(k, cur.name, ss.map(x => [x.name, x.name + ' · ' + x.n]), k);
    const c = S.cmp && S.cmp.a === A.name && S.cmp.b === B.name ? S.cmp.r : null;
    if (!c && A !== B) guard(async () => { S.cmp = { a: A.name, b: B.name, r: await api('bench/compare', { a: A.name, b: B.name }) }; render(); });
    const cell = m => !m ? '<td class="num mute">…</td>' : m.verdict === 'few' ? `<td class="num mute">${m.a && m.b ? (m.pct > 0 ? '+' : '') + dec(m.pct.toFixed(1)) + '% · ' : ''}${t('bnFew')}</td>` :
      m.verdict === 'noise' ? `<td class="num mute">${m.pct > 0 ? '+' : ''}${dec(m.pct.toFixed(1))}% · ${t('noise')}</td>` : `<td class="num ${m.verdict === 'better' ? 'up' : 'down'}">${m.pct > 0 ? '+' : ''}${dec(m.pct.toFixed(1))}% · ${t(m.verdict)}</td>`;
    const sd = v => v ? ` <span class="small mute">±${dec(v)}</span>` : '';
    const line = (label, k, sk, ck) => `<tr><td>${label}</td><td class="num">${dec(A[k] || '—')}${sd(A[sk])}</td><td class="num">${dec(B[k] || '—')}${sd(B[sk])}</td>${cell(c && c[ck])}</tr>`;
    h += group(t('bnSeries'), `<table><tr><th>${t('metric')}</th><th class="num">${pick('sA', A)}</th><th class="num">${pick('sB', B)}</th><th class="num">${t('delta')}</th></tr>` +
      `<tr><td>${t('runsN')}</td><td class="num">${A.n}</td><td class="num">${B.n}</td><td></td></tr>` + line(t('mP1'), 'p1', 'p1Sd', 'p1') + line(t('mP01'), 'p01', 'p01Sd', 'p01') + line(t('avg'), 'avg', 'avgSd', 'avg') + '</table>',
      { note: (c && A !== B ? `<b>${t('bnVerdict')}: ${t({ better:'bnKeep', worse:'bnDrop', noise:'bnSame', few:'bnMore' }[c.p1.verdict])}</b> ` : '') + t('bnSeriesD') });
  }
  return h;
}

P.history = () => {
  const j = S.st.journal.slice().reverse();
  let h = head(t('history'), t('h_history'), j.some(e => !e.reverted && !e.manual) ? btn(t('revertAll'), 'revertAll', '', 'danger') : '');
  if (S.st.journalErr) h += group('', row({ icon:'alert', tone:'warn', title: t('hsBroken'), desc: `<span class="mono">${esc(S.st.journalErr)}</span>` }));
  h += group('', j.length ? j.map(e => row({ id: 'j' + e.id, off: e.reverted, title: esc(done(e)),
    desc: `${fmtT(e.time)} · ${e.manual ? t('hsManual') : e.changes.length + ' ' + tn('changes', e.changes.length)}${e.partial ? ' · <span class="tw">' + t('hsPartial') + '</span>' : ''}`,
    value: e.reverted ? t('reverted') : '',
    ctl: e.reverted ? '' : e.manual ? btn(t('apReinstall'), 'openT', `data-w="store:${esc(e.manual)}"`) : btn(t('undo'), 'revert', `data-e="${e.id}"`),
    more: (e.changes || []).length ? `<table class="kv"><tr><th>${t('hsSetting')}</th><th>${t('hsBefore')}</th><th>${t('hsAfter')}</th></tr>${e.changes.map(c => `<tr><td>${esc(c.action.kind === 'reg' ? c.action.key + ' → ' + c.action.name : c.action.svc || c.action.setting || c.action.name || c.action.kind)}</td><td>${esc(fmtState(c.before))}</td><td>${esc(fmtState(c.after))}</td></tr>`).join('')}</table>` : '', label: done(e) })).join('') : empty(t('hsEmpty'), t('hsEmptySub'), S.mode === 'basic' ? '' : btn(t('openTw'), 'go', 'data-to="tweaks"')));
  h += group(t('recovery'), row({ title: t('sysRestore'), ctl: btn(t('lbOpen'), 'openT', 'data-w="restore"') }) + row({ title: t('openData'), ctl: btn(t('lbOpen'), 'openT', 'data-w="data"') }));
  return h;
};
const fmtState = s => !s.exists ? '—' : (s.val.t === 'dword' || s.val.t === 'qword') ? String(s.val.n || 0) : (s.val.s || '');

const loading = {};
function load(key, path, txt, after, body) {
  if (loading[key]) return;
  loading[key] = true;
  guard(async () => { try { const d = await api(path, body); if (after) after(d); S[key] = d; render(); } finally { loading[key] = false; } }, txt);
}

// old page names still arrive from findings, test data and ?page=
const ALIAS = { legacy:['tweaks','old'], apps:['cleanup','apps'], cs2:['games'], lab:['measure','ref'], bench:['measure','snap'] };
function route(p) {
  const [page, tab] = ALIAS[p] || [p];
  if (tab) S.tab[page] = tab;
  return page;
}

function render() {
  if (!S.st) return;
  const legacyN = mythsFound().length;
  const shown = S.mode === 'basic' ? [['simple','startup','cleanup'], ['history']] : [['overview','tweaks','startup','cleanup','network','games'], ['measure','history']];
  $('nav').innerHTML = shown.map(ps => ps.map(p =>
    `<a data-a="nav" data-p="${p}" tabindex="0" class="${S.page === p ? 'on' : ''}" ${S.page === p ? 'aria-current="page"' : ''}>${ico(p, 16)}${t(p)}${p === 'tweaks' && legacyN ? `<b title="${esc(t('tOld'))}">${legacyN}</b>` : ''}</a>`).join('')).join('<hr>');
  $('mode').innerHTML = ['basic','adv'].map(m => `<button data-a="mode" data-m="${m}" class="${S.mode === m ? 'on' : ''}">${t(m === 'basic' ? 'mSimple' : 'mAdv')}</button>`).join('');
  $('bname').textContent = APP(); document.title = APP();
  $('adm').textContent = t(S.st.admin ? 'admin' : 'noadmin');
  $('ver').textContent = 'v' + S.st.version;
  const main = document.querySelector('main'), y = main.scrollTop;
  // keep keyboard focus on the same control across re-renders
  const f = document.activeElement, key = f && $('page').contains(f) && f.dataset.a ? JSON.stringify(f.dataset) : null;
  $('page').innerHTML = P[S.page]();
  if (key) { const el = [...$('page').querySelectorAll('[data-a]')].find(x => JSON.stringify(x.dataset) === key); if (el) el.focus({ preventScroll:true }); }
  main.scrollTop = y;
}

// ───── actions ─────
function rpLine(rp) {
  if (!rp || !rp.status) return '';
  const tm = rp.time && fmtT(rp.time) ? ` (${esc(fmtT(rp.time))})` : '';
  if (rp.status === 'created') return `<p class="mute">${t('rpCreated').replace('{time}', tm)}</p>`;
  if (rp.status === 'recent') return `<p class="mute">${t('rpRecent').replace('{time}', tm)}</p>`;
  const why = rp.reason ? esc(rp.reason) : t(rp.why === 'noadmin' ? 'rpNoAdmin' : rp.why === 'noresult' ? 'rpNoResult' : 'rpUnknown');
  return `<p class="tw">${t('rpFailed').replace('{reason}', why)}</p>`;
}
function showResults(res, rp) {
  const okc = res.filter(r => r.ok && !r.skipped), bad = res.filter(r => r.error && !r.skipped);
  let reboot = '';
  okc.forEach(r => { const v = byId(r.id); if (v && v.reboot === 'reboot') reboot = 'reboot'; else if (v && v.reboot && !reboot) reboot = 'relogin'; });
  modal(`<header><h3>${t('doneTitle')}</h3></header><div class="body"><p>${t('applied')}: <b>${okc.length}</b>${bad.length ? ` · ${t('failed')}: <b class="down">${bad.length}</b>` : ''}</p>` +
    bad.map(r => `<p class="small"><b>${esc(L((byId(r.id) || {}).title) || r.id)}</b><br>` + (r.hint
      ? `<span class="tw">${esc(L(r.hint))}</span><br><span class="mute">${esc(r.error)}</span></p><p>${btn(t('apps') + ' →', 'goApps')}`
      : `<span class="down">${esc(r.error)}</span>`) + `</p>`).join('') +
    rpLine(rp) +
    (reboot ? `<p class="tw">${t(reboot === 'reboot' ? 'needReboot' : 'needRelogin')}</p>` : '') +
    `</div><footer>${btn(t('close'), 'closeModal', '', 'pri')}</footer>`);
}
// worked runs one change with the switch already moved and the row saying what happens.
const sleep = ms => new Promise(r => setTimeout(r, ms));
async function worked(id, on, text, fn) {
  if (S.work[id]) return;
  S.work[id] = { state:'busy', text, on }; render();
  try {
    await Promise.all([fn(), sleep(650)]);
    S.work[id] = { state:'done', text:'done' }; render();
    setTimeout(() => { delete S.work[id]; render(); }, 1600);
  } catch (e) { delete S.work[id]; render(); toast(t('err') + ': ' + e.message, true); }
}
// steps shows real progress: one call per item, each ticked when it returns.
async function steps(title, list, run) {
  const line = (x, i) => `<div class="stp" id="stp${i}"><i></i><span>${esc(x.name)}</span><b></b></div>`;
  modal(`<header><h3>${title}</h3></header><div class="bar"><i id="stpBar"></i></div><div class="body">${list.map(line).join('')}</div><footer id="stpFoot"></footer>`);
  S.locked = true;
  const out = [];
  try {
    for (let i = 0; i < list.length; i++) {
      const el = $('stp' + i); el.classList.add('busy'); el.scrollIntoView({ block:'nearest' });
      const [r] = await Promise.all([run(list[i], i), sleep(280)]);
      el.classList.remove('busy'); el.classList.add(r.ok ? 'ok' : 'bad'); el.querySelector('b').textContent = r.note || '';
      if (r.abort) { out.push(r); break; }
      $('stpBar').style.width = Math.round((i + 1) / list.length * 100) + '%';
      out.push(r);
    }
  } finally { S.locked = false; }
  return out;
}
async function applyIds(ids, rp) {
  if (ids.length === 1 && !rp) {
    const v = byId(ids[0]);
    return worked(v.id, L(v.name) ? v.status === 'on' : v.status !== 'on', 'working', async () => {
      const r = await api('apply', { ids });
      await refresh();
      const bad = r.results.filter(x => x.error && !x.skipped);
      if (bad.length) showResults(r.results); else if (v.reboot) toast(t(v.reboot === 'reboot' ? 'needReboot' : 'needRelogin'));
    });
  }
  let point = null, stop = false; const res = [];
  const list = ids.map(id => ({ id, name: act(byId(id)) }));
  if (rp) list.unshift({ id: null, name: t('rpStep') });
  try {
    await steps(t('applying'), list, async x => {
      if (x.id === null) {
        point = (await api('apply', { ids: [], restorePoint: true })).restorePoint;
        stop = !point || point.status === 'failed';
        return { ok: !stop, note: stop ? t('failed') : '', abort: stop };
      }
      const r = await api('apply', { ids: [x.id] });
      res.push(...r.results);
      const bad = r.results.find(y => y.error && !y.skipped);
      return { ok: !bad, note: bad ? t('failed') : '' };
    });
    if (stop) return askNoRP(ids, point);
    await refresh();
    showResults(res, point);
  } catch (e) { closeModal(); toast(t('err') + ': ' + e.message, true); await refresh().catch(() => {}); }
}
function askNoRP(ids, point) {
  modal(`<header><h3>${t('rpAsk')}</h3></header><div class="body">${rpLine(point || { status:'failed' })}</div><footer>${btn(t('cancel'), 'closeModal')}${btn(t('rpGo'), 'rpSkip', '', 'pri')}</footer>`);
  A.rpSkip = () => { closeModal(); applyIds(ids, false); };
}
function needAdmin(v) {
  if (!v.needsAdmin || S.st.admin) return false;
  modal(`<header><h3>${t('needAdminT')}</h3></header><div class="body"><p>${t('noadminBanner')}</p></div><footer>${btn(t('cancel'), 'closeModal')}${btn(t('restartAdmin'), 'elevate', '', 'pri')}</footer>`);
  return true;
}
function setMode(m) {
  S.mode = m;
  if (m === 'basic') S.page = 'simple';
  else if (S.page === 'simple') S.page = 'overview';
}
function chooseMode() {
  const card = (m, k) => `<div class="choice"><h2>${t(k + 'T')}</h2><p>${t(k + 'D')}</p>${btn(t('mPick'), 'mode', `data-m="${m}"`, m === 'basic' ? 'pri' : '')}</div>`;
  modal(`<header><h3>${t('mTitle')}</h3><div class="mute">${t('mSub')}</div></header><div class="body" style="display:flex;gap:12px;padding-top:8px;padding-bottom:24px">${card('basic', 'mSimple')}${card('adv', 'mAdv')}</div>`);
}
const item = (title, sub) => `<div class="li"><div><b>${title}</b>${sub ? `<div class="small mute">${sub}</div>` : ''}</div></div>`;
const effect = v => v.myth ? 'pgOld' : L(v.takes) ? 'pgTakes' : ['fps','latency','stability'].includes(v.goal) ? 'pgSmooth' : ['background','space'].includes(v.goal) ? 'pgBg' : 'pgComfort';
const applyLabel = n => tn('applyN', n).replace('{n}', n);
function planCount() {
  const n = document.querySelectorAll('.planck:checked').length, b = $('planGo');
  b.textContent = applyLabel(n); b.disabled = !n;
}
function planModal(title, ids) {
  const line = v => {
    const dis = v.needsAdmin && !S.st.admin;
    const sub = dis ? `<span class="tb">${t('needAdminT')}</span>` : (RISKY.includes(v.risk) ? `<span class="tw">${t('risk')}: ${t(v.risk)}</span> · ` : '') + esc(L(v.takes) || L(v.desc));
    return `<label class="li"><input type="checkbox" class="ck planck" data-c="plan" value="${v.id}" ${dis ? 'disabled' : 'checked'}><div><b>${esc(act(v))}</b><div class="small mute">${sub}</div></div></label>`;
  };
  const list = ids.map(byId);
  modal(`<header><h3>${title}</h3><div class="mute">${t('planNote')}</div></header><div class="body">` +
      ['pgSmooth','pgBg','pgComfort','pgOld','pgTakes'].map(k => { const g = list.filter(v => effect(v) === k); return g.length ? `<h4>${t(k)} · ${g.length}</h4>` + g.map(line).join('') : ''; }).join('') +
      `</div><footer><label style="flex:1;display:flex;gap:8px;align-items:center;min-height:44px" class="small mute"><input type="checkbox" class="ck" id="rp" ${S.st.admin ? 'checked' : 'disabled'}>${t('restorePoint')}</label>${btn(t('cancel'), 'closeModal')}<button class="btn pri" id="planGo" data-a="planApply"></button></footer>`);
  planCount();
}
const adminNote = () => `<p class="tw"><b>${t('downAdmin')}.</b> ${t('downAdminD')}</p>`;
const A = {
  nav: d => { S.page = route(d.p); S.menu = null; if (S.page === 'cleanup' || S.page === 'simple') { S.clean = null; S.sel = {}; S.apps = null; S.progs = null; S.progsAll = false; S.prQ = ''; S.storage = null; S.tab.cleanup = 'files'; } if (S.page === 'network') S.net = null; if (S.page === 'startup') S.startup = null; if (S.page === 'games') S.cs2 = null; if (S.page === 'measure') { S.bench = null; S.cmp = null; S.lab = null; } render(); document.querySelector('main').scrollTop = 0; refresh().catch(() => {}); },
  go: d => {
    closeModal();
    if (d.to === 'storage' || EXT[d.to]) return A.openT({ w: d.to });
    if (P[d.to] || ALIAS[d.to]) return A.nav({ p: d.to });
    const v = byId(d.to);
    S.page = 'tweaks'; S.tab.tweaks = v && v.myth ? 'old' : 'all'; S.cat = 'all'; S.open[d.to] = true; render();
    const el = document.querySelector(`#page [data-id="${d.to}"]`); if (el) el.scrollIntoView({ block:'center' });
  },
  tab: d => { S.tab[d.k] = d.v; render(); if (d.k === 'cleanup') document.querySelector('main').scrollTop = 0; },
  prQ: () => {},
  open: (d, el) => {
    const on = S.open[d.id] = !S.open[d.id];
    const it = el.closest('.it'), fold = it && it.nextElementSibling;
    if (!fold || !fold.classList.contains('fold')) return render(); // table rows are redrawn
    fold.classList.toggle('open', on); fold.inert = !on;
    const c = it.querySelector('.chev'); if (c) { c.classList.toggle('open', on); c.setAttribute('aria-expanded', on); }
    const line = it.querySelector('.d'); if (line && !on) line.classList.add('one'); else if (line) line.classList.remove('one');
  },
  profile: d => { S.profile = +d.v; api('prefs', { profile: S.profile }).catch(() => {}); render(); },
  closeModal,
  howto: d => {
    const f = S.st.findings[+d.p];
    modal(`<header><h3>${esc(L(f.title))}</h3></header><div class="body"><p>${esc(L(f.text))}</p></div><footer>${EXT[f.go] ? btn(t('close'), 'closeModal') + btn(t(EXT[f.go]), 'openT', `data-w="${f.go}"`, 'pri') : (f.go ? btn(f.go === 'lab' ? t('toData') : esc(L((f.row || {}).act) || t('lbOpen')), 'go', `data-to="${f.go}"`) : '') + btn(t('close'), 'closeModal', '', 'pri')}</footer>`);
  },
  mode: d => { closeModal(); setMode(d.m); api('prefs', { mode: S.mode }).catch(() => {}); render(); },
  elevate: () => guard(() => api('elevate')),
  openT: d => guard(() => api('open', { what: d.w })),
  plan: () => {
    const basic = S.mode === 'basic';
    planModal(basic ? t('sFix') : t('planTitle') + ' · ' + t('p' + S.profile), basic ? basicPlan() : S.st.plans[S.profile]);
  },
  down: d => {
    const p = d && d.p !== undefined ? +d.p : S.profile, dp = S.st.down[p], dis = dp.needsAdmin && !S.st.admin;
    S.downP = p;
    const li = (it, keep) => item(esc(nameAct(it)), [it.tier ? t('inProfile') + ' “' + t('p' + it.tier) + '”' : '', it.time ? fmtT(it.time) : '', !keep && it.needsAdmin && !S.st.admin ? `<span class="tb">${t('needAdminT')}</span>` : ''].filter(Boolean).join(' · '));
    // without admin the window says so and offers the restart instead of a silently disabled button (user report 26.11)
    modal(`<header><h3>${p === 0 ? t('downTo0') : t('downTitle') + ' · ' + t('p' + p)}</h3><div class="mute">${t(p === 0 ? 'undoAllD' : 'downNote')}</div></header><div class="body">` +
      (dis ? adminNote() : '') + dp.revert.map(it => li(it)).join('') +
      (dp.keep.length ? `<h4>${t('downKeep')}</h4>` + dp.keep.map(it => li(it, true)).join('') : '') +
      `</div><footer>${btn(t('cancel'), 'closeModal')}` +
      (dis ? btn(t('restartAdmin'), 'elevate', '', 'pri') : btn(`${t('downGo')} (${dp.revert.length})`, 'downGo', '', 'danger', !dp.revert.length)) + `</footer>`);
  },
  downGo: () => { closeModal(); guard(async () => {
    try { const r = await api('downgrade', { profile: S.downP }); toast(t('revertedN') + ': ' + r.reverted); }
    finally { S.startup = null; await refresh(); } // a partly failed downgrade still changed things: show the real state
  }, t('applying')); },
  defaults: () => {
    const dp = S.st.defaults, dis = dp.needsAdmin && dp.change.length && !S.st.admin;
    const li = (it, unk) => item(esc(nameAct(it)), [unk ? esc(L(it.why)) : '', it.entryId ? t('defVex') : '', !unk && it.needsAdmin && !S.st.admin ? `<span class="tb">${t('needAdminT')}</span>` : ''].filter(Boolean).join(' · '));
    modal(`<header><h3>${t('defTitle')}</h3><div class="mute">${t('defNote')}</div></header><div class="body">` +
      (dis ? adminNote() : '') +
      (dp.change.length ? dp.change.map(it => li(it)).join('') : `<p class="mute">${t('defNoneD')}</p>`) +
      (dp.unknown.length ? `<h4>${t('defUnknown')} (${dp.unknown.length})</h4>` + dp.unknown.map(it => li(it, true)).join('') : '') +
      `</div><footer>${btn(t('cancel'), 'closeModal')}` +
      (dis ? btn(t('restartAdmin'), 'elevate', '', 'pri') : btn(`${t('defGo')} (${dp.change.length})`, 'defaultsGo', '', 'danger', !dp.change.length)) + `</footer>`);
  },
  defaultsGo: () => { closeModal(); guard(async () => {
    try { const r = await api('resetDefaults'); toast(t('resetN') + ': ' + r.reset); }
    finally { S.startup = null; await refresh(); } // a partly failed reset still changed things: show the real state
  }, t('applying')); },
  planApply: () => { const ids = [...document.querySelectorAll('.planck:checked')].map(x => x.value), rp = $('rp').checked; closeModal(); if (ids.length) applyIds(ids, rp); },
  toggle: d => {
    const v = byId(d.id);
    if (needAdmin(v)) return;
    if (v.status === 'on') {
      if (v.entryId) worked(v.id, !!L(v.name), 'reverting', async () => { await api('revert', { entry: v.entryId }); await refresh(); });
      return;
    }
    if (RISKY.includes(v.risk)) {
      modal(`<header><h3>${t('confirmRisk')}</h3></header><div class="body"><p><b>${esc(L(v.title))}</b></p><p>${esc(L(v.why))}</p><p class="small mute">${meta(v)}</p></div><footer>${btn(t('cancel'), 'closeModal')}${btn(t('iUnderstand'), 'applyOne', `data-id="${v.id}"`, 'danger')}</footer>`);
      return;
    }
    applyIds([v.id]);
  },
  goApps: () => { closeModal(); A.nav({ p: 'apps' }); },
  applyOne: d => { closeModal(); const v = byId(d.id); if (!needAdmin(v)) applyIds([d.id]); },
  legacyAll: () => planModal(t('sRestore'), mythsFound().map(v => v.id)),
  revert: d => guard(async () => { await api('revert', { entry: +d.e }); await refresh(); }, t('applying')),
  revertAll: () => {
    const list = (S.st.journal || []).filter(e => !e.reverted && !e.manual).reverse();
    if (!list.length) return;
    const basic = S.mode === 'basic';
    modal(`<header><h3>${t(basic ? 'sUndo' : 'revertAll')}</h3><div class="mute">${t(basic ? 'undoAsk' : 'undoAskAdv')}</div></header><div class="body">` +
      list.map(e => item(esc(done(e)), fmtT(e.time))).join('') +
      (S.st.admin ? '' : `<p class="small tw">${t('undoAdmin')}</p>`) +
      `<p class="small mute">${t('undoKeep')}</p></div><footer>${btn(t('cancel'), 'closeModal')}${btn(t(basic ? 'undoDo' : 'revertAll'), 'revertAllGo', '', 'pri')}</footer>`);
  },
  revertAllGo: () => { closeModal(); guard(async () => { try { const r = await api('revertAll'); toast(t('revertedN') + ': ' + r.reverted); } finally { S.startup = null; await refresh(); } }, t('applying')); },
  stToggle: d => { const it = S.startup[+d.n]; worked('st:' + it.id, !it.enabled, 'working', async () => { await api('startup/toggle', { id: it.id, enable: !it.enabled }); S.startup = await api('startup'); await refresh(); }); },
  menu: (d, el) => { const box = el.parentElement, on = !box.classList.contains('open'); closeMenu(); if (on) { S.menu = d.n; box.classList.add('open'); el.setAttribute('aria-expanded', 'true'); } },
  pick: d => { closeMenu(); if (d.n === 'cat') S.cat = d.v; else { S[d.n] = d.v; S.cmp = null; } render(); },
  clRescan: () => { S.clean = null; S.sel = {}; S.storage = null; S.stRescan = true; render(); },
  ntTest: () => guard(async () => { S.net = await api('net', { refresh: true }); S.ping = await api('net/ping'); render(); busy(t('ntBenching')); S.dnsb = await api('net/dns'); render(); }, t('ntRunning')),
  ntFlush: () => guard(async () => { await api('net/flush'); toast(t('ntFlushed')); }),
  ntSetDns: d => { const act = (S.net.info.adapters || []).find(a => a.status === 'Up' && (a.gateway || []).length); if (!act) return;
    guard(async () => { await api('net/setdns', { guid: act.guid, provider: d.p }); S.net = await api('net'); S.dnsb = null; toast(t('ntDnsSet')); await refresh(); }, t('applying')); },
  apRun: () => {
    const sel = S.apps.filter(a => S.appSel[a.full]), full = sel.map(a => a.full);
    modal(`<header><h3>${t('apps')}</h3></header><div class="body"><p>${t('apConfirm')}</p><p class="small mute">${sel.map(a => esc(L(a.title))).join(', ')}</p></div><footer>${btn(t('cancel'), 'closeModal')}${btn(t('apRemove'), 'apConfirm', '', 'danger')}</footer>`);
    A.apConfirm = () => { closeModal(); guard(async () => { const r = await api('apps/remove', { full }); toast(t('apRemoved') + ': ' + r.removed.length + (r.error ? ' · ' + r.error : ''), !!r.error); S.apps = null; await refresh(); }, t('applying')); };
  },
  clQuick: d => {
    const list = recItems(REC.find(r => r.k === d.k)).filter(it => !cleanDis(it) && cleanBytes(it) > 0);
    if (!list.length) return;
    modal(`<header><h3>${t('clReview')}</h3></header><div class="body">` + list.map(it => `<div class="sumline"><span>${esc(L(it.title))}<small>${t('clPermanent')}</small></span><b>${fmtB(cleanBytes(it))}</b></div>`).join('') +
      `</div><footer>${btn(t('cancel'), 'closeModal')}${btn(`${t('clVerb')} ${fmtB(list.reduce((a, it) => a + cleanBytes(it), 0))}`, 'clConfirm', '', 'pri')}</footer>`);
    A.clConfirm = () => runClean(list);
  },
  clOpen: d => { S.review = d.k; recItems(REC.find(r => r.k === d.k)).forEach(it => { S.sel[it.id] = false; }); drawReview(); },
  clReviewed: () => runClean(recItems(REC.find(r => r.k === S.review)).filter(it => S.sel[it.id] && !cleanDis(it) && cleanBytes(it) > 0)),
  fdGo: d => { S.dirPath = d.p; loadFolders(); },
  fdOpen: d => guard(() => api('folders/open', { path: d.p })),
  fdDrive: d => { const drive = d.d || d.v; S.page = 'cleanup'; if (!S.drives) loadDrives(); S.tab.cleanup = 'folders'; S.dirDrive = drive; S.dirPath = ''; S.dirAll = null; S.dir = null; loadFolders(); render(); document.querySelector('main').scrollTop = 0; },
  fdAll: () => { S.dirAll = S.dir.path; render(); },
  fdRescan: () => { S.dir = null; loadFolders(true); render(); },
  prAll: () => { S.progsAll = true; render(); },
  prRescan: () => { S.progs = null; S.apps = null; render(); },
  prRun: d => guard(async () => { const p = S.progs[+d.n], r = await api('programs/uninstall', { id: p.id }); toast(t(r.how === 'settings' ? 'prSettings' : 'prRunning')); }),
  csApply: () => guard(async () => { await api('cs2/apply', S.cs); toast(t('csApplied')); S.cs2 = await api('cs2'); render(); }, t('applying')),
  csRestore: () => guard(async () => { await api('cs2/restore'); toast(t('csRestored')); S.cs2 = await api('cs2'); render(); }, t('applying')),
  bnTake: d => {
    if (S.measuring) return toast(t('mRunning')); // a cancelled run is still finishing
    S.measuring = true;
    // the measurement cannot be interrupted; “Cancel” drops its result
    let dropped = false;
    modal(`<header><h3>${t('mRunning')}</h3><div class="mute">${t('bnRunning')}</div></header><div class="bar ind"><i></i></div><footer>${btn(t('cancel'), 'bnCancel')}</footer>`);
    S.locked = true;
    A.bnCancel = () => { dropped = true; S.locked = false; closeModal(); };
    guard(async () => {
      try {
        const r = await api('bench/run', { label: d.l });
        if (dropped) await api('bench/delete', { id: r.id });
      } finally { S.measuring = false; if (!dropped) { S.locked = false; closeModal(); } }
      S.bench = await api('bench'); render();
    });
  },
  bnReset: () => guard(async () => { // a new "before" hides the older pair without deleting it
    await api('bench/run', { label: 'before' }); S.bench = await api('bench'); render(); }, t('bnRunning')),
  bnDel: d => guard(async () => { await api('bench/delete', { id: +d.id }); S.bench = null; S.cmp = null; render(); }),
  bnPickFile: () => $('bnFile').click(),
  labAll: d => { S.labAll = !!d.v; render(); },
  c0Toggle: () => guard(async () => { S.cs2.core0 = await api('cs2/core0', { enable: !S.cs2.core0.enabled }); render(); }),
};

document.addEventListener('click', e => {
  if (!e.target.closest('.dd')) closeMenu();
  if (e.target === $('modal')) return closeModal();
  if (e.target.closest('input,select,label')) return;
  const el = e.target.closest('[data-a]');
  if (!el || el.disabled) return;
  A[el.dataset.a](el.dataset, el);
});
document.addEventListener('change', e => {
  const el = e.target, c = el.dataset.c;
  if (c === 'plan') planCount();
  else if (c === 'clSel') { S.sel[el.dataset.id] = el.checked; drawReview(); }
  else if (c === 'csSel') { S.cs[el.dataset.id] = el.checked; render(); }
  else if (c === 'clPart') { S.clSkip[el.dataset.p] = !el.checked; drawReview(); }
  else if (c === 'apSel') { S.appSel[el.dataset.id] = el.checked; render(); }
  else if (el.id === 'bnFile' && el.files.length) {
    const files = [...el.files].sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true }));
    guard(async () => {
      for (const f of files) await api('bench/import', { label: f.name.replace(/\.[^.]+$/, ''), data: await f.text() });
      S.cmp = null; S.bench = await api('bench'); render();
    }, t('applying'));
  }
});
document.addEventListener('input', e => {
  if (e.target.dataset.c === 'prQ') { S.prQ = e.target.value; $('prList').innerHTML = prRows(); }
});
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') { closeMenu(); return closeModal(); }
  // links and clickable table rows are reachable by Tab, so Enter and Space must work on them
  if ((e.key === 'Enter' || e.key === ' ') && e.target.matches('a[data-a],tr[data-a]')) { e.preventDefault(); e.target.click(); }
});

(async () => {
  try {
    const p = await api('prefs');
    if (typeof p.profile === 'number' && p.profile >= 0 && p.profile <= 3) S.profile = p.profile; // 0 ("as before VEXORA") is a valid choice too
    if (p.mode) setMode(p.mode);
    if (QP && (P[QP] || ALIAS[QP])) S.page = route(QP);
    await refresh();
    if (!p.mode && !QP) chooseMode();
    setInterval(() => api('ping').catch(() => {}), 10000);
  } catch (e) { $('page').innerHTML = `<div class="list">${empty(esc(e.message))}</div>`; }
})();
