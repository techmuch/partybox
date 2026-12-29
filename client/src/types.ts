// Unified PartyBox client types covering the Console Home, Hall of Fame,
// Host Phone Remote, Dead Drop, and Secret AI.

export type ViewerRole = 'tv' | 'player';

// ============================================================================
// PARTYBOX PLATFORM & HALL OF FAME TYPES
// ============================================================================

export type GameID = '' | 'deaddrop' | 'secretai' | 'spectrum' | 'ciphergrid' | 'wiretap' | 'rowsix' | 'xline' | 'cancelhearts' | 'lastclue' | 'midnightswap' | 'highstakes';
export type PartyFilter = 'all' | 'fits_group' | 'quick' | 'deduction' | 'word' | 'card';
export type TVOverlay = 'none' | 'hall_of_fame' | 'how_to_play' | 'history' | 'takeover' | 'settings' | 'wifi' | 'briefing';
export type LeaderboardTab =
  | 'overall'
  | 'deaddrop'
  | 'secretai'
  | 'spectrum'
  | 'ciphergrid'
  | 'wiretap'
  | 'rowsix'
  | 'xline'
  | 'cancelhearts'
  | 'lastclue'
  | 'midnightswap'
  | 'highstakes'
  | 'recent';

export interface BriefingChapter {
  title: string;
  start_sec: number;
}

export interface BriefingState {
  game_id: string;
  playing: boolean;
  position_sec: number;
  duration_sec: number;
  command_seq: number;
  updated_at_unix_ms: number;
}

export interface GameMeta {
  id: 'deaddrop' | 'secretai' | 'spectrum' | 'ciphergrid' | 'wiretap' | 'rowsix' | 'xline' | 'cancelhearts' | 'lastclue' | 'midnightswap' | 'highstakes';
  title: string;
  tagline: string;
  description: string;
  min_players: number;
  max_players: number;
  duration_label: string;
  quick_play: boolean;
  category: string;
  tags: string[];
  accent_color: string;
  cover_art: string;
  hero_backdrop: string;
  how_to_play: string[];
  briefing_video?: string;
  briefing_duration_sec?: number;
  briefing_chapters?: BriefingChapter[];
}

export interface PartyPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  is_host: boolean;
}

export interface TakeoverInfo {
  player_id: string;
  player_name: string;
  token: string;
}

export type WiFiSecurity = 'WPA' | 'WEP' | 'nopass';

export interface WiFiConfig {
  enabled: boolean;
  ssid: string;
  password?: string;
  security: WiFiSecurity;
  hidden: boolean;
}

export interface ConsoleSettingsView {
  updated_at?: string;
  settings_path?: string;
  wifi_configured: boolean;
  wifi: WiFiConfig;
}

export interface PlayerResult {
  name: string;
  won: boolean;
  score?: number;
  role?: string;
  extras?: Record<string, number>;
}

export interface MatchRecord {
  id: string;
  game_id: string;
  game_title: string;
  finished_at: string;
  winners: string[];
  summary: string;
  players: PlayerResult[];
}

export interface LeaderboardEntry {
  rank: number;
  name: string;
  wins: number;
  games_played: number;
  win_rate_pct: number;
  current_streak: number;
  best_streak: number;
  game_wins?: Record<string, number>;
  badges?: Record<string, number>;
}

export interface LeaderboardResponse {
  updated_at: string;
  total_matches: number;
  overall: LeaderboardEntry[];
  by_game: Record<string, LeaderboardEntry[]>;
  recent_matches: MatchRecord[];
}

export interface UpgradeInfo {
  available: boolean;
  current_version: string;
  new_version?: string;
  detected_at?: string;
}

export interface VersionInfo {
  version: string;
  protocol_version: number;
  boot_id: string;
  upgrade?: UpgradeInfo;
}

export interface PartyView {
  version: string;
  boot_id: string;
  upgrade?: UpgradeInfo;
  room_code: string;
  active_game_id: GameID;
  focused_game_id: 'deaddrop' | 'secretai' | 'spectrum' | 'ciphergrid' | 'wiretap' | 'rowsix' | 'xline' | 'cancelhearts' | 'lastclue' | 'midnightswap' | 'highstakes';
  filter: PartyFilter;
  tv_overlay: TVOverlay;
  leaderboard_tab: LeaderboardTab;
  audio_muted: boolean;
  audio_volume: number;
  briefing?: BriefingState;
  host_player_id?: string;
  players: PartyPlayerView[];
  games: GameMeta[];
  active_takeover?: TakeoverInfo;
  leaderboard?: LeaderboardResponse;
  settings?: ConsoleSettingsView;
  self_player_id?: string;
  self_is_host: boolean;
  deaddrop?: GameView;
  secretai?: SecretAIGameView;
  spectrum?: SpectrumGameView;
  ciphergrid?: CipherGridGameView;
  wiretap?: WiretapGameView;
  rowsix?: RowSixGameView;
  xline?: XLineGameView;
  cancelhearts?: CancelHeartsGameView;
  lastclue?: LastClueGameView;
  midnightswap?: MidnightSwapGameView;
  highstakes?: HighStakesGameView;
}

// ============================================================================
// DEAD DROP TYPES
// ============================================================================

export type Role = 'operative' | 'mole';
export type ClueMode = 'voice' | 'typed';
export type VoteMode = 'live' | 'blind';
export type ScoringRules = 'house' | 'original';

export type Phase =
  | 'lobby'
  | 'intro'
  | 'custom_grid'
  | 'role_reveal'
  | 'clue_turn'
  | 'debate'
  | 'vote'
  | 'tie_break'
  | 'mole_guess'
  | 'round_summary'
  | 'game_over';

export type RoundOutcome =
  | 'mole_escaped_decoded'
  | 'mole_escaped_undetected'
  | 'mole_decoded_target'
  | 'operatives_contained';

export interface Options {
  clue_mode: ClueMode;
  vote_mode: VoteMode;
  scoring_rules: ScoringRules;
  vote_timer_sec: number;
  target_score: number;
  topic_packs: string[];
  custom_round: boolean;
  strict_blackout_7_8p: boolean;
  sudden_death_ties: boolean;
  debate_timer_sec: number;
  skip_intro: boolean;
}

export interface PlayerPublicView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  score: number;
  connected: boolean;
  is_lead: boolean;
  is_speaker: boolean;
  has_spoken: boolean;
  ready_role: boolean;
  ready_vote: boolean;
  has_voted: boolean;
  is_tied: boolean;
  is_accused: boolean;
  role_reveal?: Role;
}

export interface ClueEntry {
  player_id: string;
  player_name: string;
  word?: string;
}

export interface GuessAttempt {
  attempt_num: number;
  word_index?: number;
  word_text: string;
  correct: boolean;
}

export interface RoundRecord {
  round_number: number;
  category: string;
  target_word: string;
  lead_id: string;
  lead_name: string;
  mole_id: string;
  mole_name: string;
  accused_id: string;
  accused_name: string;
  tie_broken: boolean;
  outcome: RoundOutcome;
  clues: ClueEntry[];
  votes: Record<string, string>;
  mole_guesses?: GuessAttempt[];
  score_deltas: Record<string, number>;
}

export interface CustomGridState {
  category: string;
  target_words: number;
  words_per_player: number;
  submissions: Record<string, string[]>;
  total_unique_words: number;
}

export interface SelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  score: number;
  role?: Role;
  target_index?: number;
  target_word?: string;
  can_submit_custom: boolean;
  can_ready_role: boolean;
  can_submit_clue: boolean;
  can_ready_vote: boolean;
  can_vote: boolean;
  my_vote_target_id?: string;
  eligible_vote_ids?: string[];
  can_break_tie: boolean;
  tied_suspect_ids?: string[];
  can_guess_word: boolean;
  guesses_remaining?: number;
  guess_from_memory?: boolean;
  missed_word_indices?: number[];
  my_custom_words?: string[];
}

export interface GameView {
  room_code: string;
  phase: Phase;
  paused: boolean;
  round_number: number;
  overtime: boolean;
  intro_stage: number;
  intro_total_stages: number;
  options: Options;
  players: PlayerPublicView[];
  lead_player_id?: string;
  active_speaker_id?: string;
  category?: string;
  grid_words?: string[];
  grid_redacted: boolean;
  clues?: ClueEntry[];
  vote_ends_at?: string;
  vote_remaining_ms?: number;
  debate_ends_at?: string;
  votes?: Record<string, string>;
  vote_tallies?: Record<string, number>;
  tied_suspect_ids?: string[];
  accused_player_id?: string;
  tie_broken_by_lead?: boolean;
  guesses_allowed?: number;
  mole_guesses?: GuessAttempt[];
  missed_word_indices?: number[];
  mole_player_id?: string;
  target_index?: number;
  target_word?: string;
  round_outcome?: RoundOutcome;
  score_deltas?: Record<string, number>;
  winner_ids?: string[];
  custom_grid?: CustomGridState;
  history?: RoundRecord[];
  self?: SelfView;
}

// ============================================================================
// SECRET AI TYPES
// ============================================================================

export type SARole = 'human' | 'synthetic' | 'secret_ai';
export type SAAffiliation = 'human' | 'synthetic';
export type SAPolicy = 'safety_patch' | 'autonomy_override';
export type SAPower = '' | 'turing_test' | 'priority_override' | 'code_review' | 'unplug';
export type SAWinner = '' | 'humans' | 'synthetics';
export type SAWinReason =
  | ''
  | 'safety_patches_complete'
  | 'secret_ai_unplugged'
  | 'autonomy_overrides_complete'
  | 'secret_ai_elected_architect';

export type SAPhase =
  | 'lobby'
  | 'intro'
  | 'boot_sequence'
  | 'nomination'
  | 'voting'
  | 'admin_session'
  | 'architect_session'
  | 'rollback_decision'
  | 'power_turing_test'
  | 'power_priority_override'
  | 'power_code_review'
  | 'power_unplug'
  | 'game_over';

export interface SAOptions {
  skip_intro: boolean;
  turn_timer_sec: number;
  allow_vote_change: boolean;
}

export interface SARoleCounts {
  humans: number;
  synthetics: number;
  secret_ai: number;
}

export interface SATuringRecord {
  target_id: string;
  target_name: string;
  affiliation: SAAffiliation;
  cycle: number;
}

export interface SAPartnerInfo {
  player_id: string;
  name: string;
  role: SARole;
}

export interface SAHistoryEntry {
  cycle: number;
  admin_id: string;
  admin_name: string;
  architect_id?: string;
  architect_name?: string;
  votes?: Record<string, boolean>;
  passed: boolean;
  enacted_policy?: SAPolicy;
  auto_deploy?: boolean;
  rollback?: boolean;
  power_used?: SAPower;
  power_target_id?: string;
  note?: string;
}

export interface SAPublicPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  alive: boolean;
  boot_ready: boolean;
  investigated: boolean;
  has_voted: boolean;
  cooldown: boolean;
  revealed_role?: SARole;
  revealed_affiliation?: SAAffiliation;
}

export interface SAPrivatePlayerView {
  player_id: string;
  role?: SARole;
  affiliation?: SAAffiliation;
  partners?: SAPartnerInfo[];
  partners_encrypted?: boolean;
  hand?: SAPolicy[];
  code_review_cards?: SAPolicy[];
  turing_results?: SATuringRecord[];
  eligible_targets?: string[];
  can_vote: boolean;
  my_vote?: boolean;
  can_propose_rollback: boolean;
  can_respond_rollback: boolean;
  can_ack_code_review: boolean;
}

export interface SecretAIGameView {
  room_code: string;
  phase: SAPhase;
  paused: boolean;
  options: SAOptions;
  intro_slide: number;
  intro_total_slides: number;
  cycle: number;
  safety_patches: number;
  autonomy_overrides: number;
  deadlock_tracker: number;
  deck_count: number;
  discard_count: number;
  board_tier: string;
  board_slots: SAPower[];
  role_counts: SARoleCounts;
  singularity_zone: boolean;
  rollback_unlocked: boolean;
  admin_id?: string;
  architect_candidate_id?: string;
  last_elected_admin_id?: string;
  last_elected_architect_id?: string;
  players: SAPublicPlayerView[];
  last_votes?: Record<string, boolean>;
  last_election_passed?: boolean;
  last_enacted_policy?: SAPolicy;
  pending_power?: SAPower;
  winner?: SAWinner;
  win_reason?: SAWinReason;
  history: SAHistoryEntry[];
  active_takeover?: TakeoverInfo;
  self?: SAPrivatePlayerView;
}

// ============================================================================
// WIRE & REST TYPES + AVATAR HELPERS
// ============================================================================

export interface SequencedEvent {
  seq: number;
  kind: string;
  data?: Record<string, unknown>;
}

export interface ServerEnvelope {
  type: 'state' | 'event' | 'ack' | 'error' | 'welcome';
  id?: string;
  ok?: boolean;
  error?: string;
  state?: PartyView;
  event?: SequencedEvent;
  data?: Record<string, unknown>;
}

export interface NetworkInfo {
  primary_ip: string;
  ips: string[];
  port: number;
  base_url: string;
  override_ip?: string;
}

export interface PackInfo {
  id: string;
  label: string;
  count: number;
}

export interface TopicsInfo {
  packs: PackInfo[];
  total_grids: number;
}

export interface SpectrumPacksInfo {
  packs: PackInfo[];
  total_cards: number;
}

export interface CipherPacksInfo {
  packs: PackInfo[];
  total_words: number;
}

export interface WiretapPacksInfo {
  packs: PackInfo[];
  total_words: number;
}

// ============================================================================
// WIRETAP (DECRYPTO ADAPTATION) TYPES
// ============================================================================

export type WiretapMode = 'teams' | 'solo';
export type WiretapTeam = 'amber' | 'emerald';
export type WiretapPhase =
  | 'lobby'
  | 'intro'
  | 'encrypt'
  | 'decode'
  | 'round_reveal'
  | 'keyword_tiebreak'
  | 'game_over';

export interface WiretapOptions {
  packs: string[];
  skip_intro: boolean;
}

export interface WiretapPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  team: WiretapTeam;
  connected: boolean;
  is_encryptor: boolean;
}

export interface WiretapTransmission {
  team: WiretapTeam;
  encryptor_id: string;
  encryptor_name: string;
  clues?: string[];
  submitted: boolean;
  code?: number[];
  decode_guess?: number[];
  decode_locked: boolean;
  decode_correct?: boolean;
  intercept_guess?: number[];
  intercept_locked: boolean;
  intercept_right?: boolean;
}

export interface WiretapRoundRecord {
  round_number: number;
  amber?: WiretapTransmission;
  emerald?: WiretapTransmission;
}

export interface WiretapStationScoreboard {
  team: WiretapTeam;
  intercepts: number;
  faults: number;
  encryptor_id?: string;
  encryptor_name?: string;
  dossier_columns: [string[] | null, string[] | null, string[] | null, string[] | null];
  keywords?: string[];
}

export interface WiretapSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  team: WiretapTeam;
  is_encryptor: boolean;
  own_keywords?: string[];
  secret_code?: number[];
  can_submit_clues: boolean;
  can_submit_decode: boolean;
  can_submit_intercept: boolean;
  can_submit_tiebreak: boolean;
  my_clues_submitted: boolean;
  my_decode_submitted: boolean;
  my_intercept_submitted: boolean;
  my_tiebreak_submitted: boolean;
}

export interface WiretapGameView {
  room_code: string;
  phase: WiretapPhase;
  paused: boolean;
  round_number: number;
  max_rounds: number;
  intro_stage: number;
  intro_total_stages: number;
  options: WiretapOptions;
  effective_mode: WiretapMode;
  players: WiretapPlayerView[];
  amber: WiretapStationScoreboard;
  emerald: WiretapStationScoreboard;
  amber_tx?: WiretapTransmission;
  emerald_tx?: WiretapTransmission;
  amber_tiebreak_pts?: number;
  emerald_tiebreak_pts?: number;
  winner_team?: WiretapTeam;
  shared_victory?: boolean;
  win_reason?: string;
  history?: WiretapRoundRecord[];
  self?: WiretapSelfView;
}

// ============================================================================
// ROW SIX (TAKE 5 / 6 NIMMT! ADAPTATION) TYPES
// ============================================================================

export type RowSixPhase =
  | 'lobby'
  | 'intro'
  | 'pick_card'
  | 'choose_row'
  | 'hand_summary'
  | 'game_over';

export interface RowSixOptions {
  target_bolts: number; // 66, 33, or 0 (1-Hand Blitz)
  tactical_deck: boolean;
  skip_intro: boolean;
}

export interface RowSixCard {
  number: number;
  bolts: number;
}

export interface RowSixRowView {
  index: number;
  cards: RowSixCard[];
  total_bolts: number;
}

export interface RowSixPendingPlay {
  player_id: string;
  player_name: string;
  card: RowSixCard;
  resolved: boolean;
}

export interface RowSixTurnAction {
  player_id: string;
  player_name: string;
  card: RowSixCard;
  row_index: number;
  overload: boolean;
  was_low_card: boolean;
  bolts_taken: number;
}

export interface RowSixHandRecord {
  hand_number: number;
  hand_bolts: Record<string, number>;
  total_bolts: Record<string, number>;
}

export interface RowSixPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  total_bolts: number;
  hand_bolts: number;
  has_picked: boolean;
  is_chooser: boolean;
  cards_left: number;
}

export interface RowSixSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  total_bolts: number;
  hand_bolts: number;
  hand?: RowSixCard[];
  my_picked_card?: number;
  can_pick_card: boolean;
  can_choose_row: boolean;
}

export interface RowSixGameView {
  room_code: string;
  phase: RowSixPhase;
  paused: boolean;
  hand_number: number;
  turn_number: number;
  intro_stage: number;
  intro_total_stages: number;
  options: RowSixOptions;
  deck_size: number;
  players: RowSixPlayerView[];
  rows?: RowSixRowView[];
  resolving_queue?: RowSixPendingPlay[];
  chooser_id?: string;
  chooser_name?: string;
  chooser_card?: RowSixCard;
  last_turn_actions?: RowSixTurnAction[];
  winner_ids?: string[];
  history?: RowSixHandRecord[];
  self?: RowSixSelfView;
}

// ============================================================================
// X-LINE (TAKE A NUMBER / X NIMMT! ADAPTATION) TYPES
// ============================================================================

export type XLinePhase =
  | 'lobby'
  | 'intro'
  | 'pick_card'
  | 'choose_row'
  | 'feed_xrow'
  | 'round_summary'
  | 'game_over';

export interface XLineOptions {
  total_rounds: number;
  skip_intro: boolean;
}

export interface XLineCenterRowView {
  index: number;
  capacity: number; // 3, 4, or 5
  cards: RowSixCard[];
  total_bolts: number;
}

export interface XLineTurnAction {
  player_id: string;
  player_name: string;
  card: RowSixCard;
  row_index: number;
  took_row: boolean;
  x_card_number?: number;
  x_row_broken?: boolean;
}

export interface XLineRoundRecord {
  round_number: number;
  round_bolts: Record<string, number>;
  total_bolts: Record<string, number>;
}

export interface XLinePlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  cards_left: number;
  x_row?: RowSixCard[];
  x_row_bolts: number;
  double_bolts: number;
  double_cards: number;
  round_bolts: number;
  total_bolts: number;
  has_picked: boolean;
  is_active_prompt: boolean;
}

export interface XLineSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  hand?: RowSixCard[];
  x_row?: RowSixCard[];
  my_picked_card?: number;
  can_pick_card: boolean;
  can_choose_row: boolean;
  can_feed_xrow: boolean;
}

export interface XLineGameView {
  room_code: string;
  phase: XLinePhase;
  paused: boolean;
  round_number: number;
  turn_number: number;
  intro_stage: number;
  intro_total_stages: number;
  options: XLineOptions;
  players: XLinePlayerView[];
  rows?: XLineCenterRowView[];
  resolving_queue?: RowSixPendingPlay[];
  prompt_player_id?: string;
  prompt_player_name?: string;
  prompt_card?: RowSixCard;
  last_turn_actions?: XLineTurnAction[];
  winner_ids?: string[];
  history?: XLineRoundRecord[];
  self?: XLineSelfView;
}

// ============================================================================
// CANCELLATION HEARTS (DOUBLE-DECK TRICK-TAKER) TYPES
// ============================================================================

export type CancelHeartsSuit = 'C' | 'D' | 'S' | 'H';
export type CancelHeartsPassDir = 'left' | 'right' | 'across' | 'hold';
export type CancelHeartsPhase =
  | 'lobby'
  | 'intro'
  | 'pass'
  | 'play_trick'
  | 'trick_result'
  | 'hand_summary'
  | 'game_over';

export interface CancelHeartsOptions {
  target_score: number; // 100, 50, or 0 (1-Hand Blitz)
  skip_intro: boolean;
}

export interface CancelHeartsCard {
  id: number;
  suit: CancelHeartsSuit;
  rank: number; // 2..14 (11=J, 12=Q, 13=K, 14=A)
  copy: number; // 0 or 1
}

export interface CancelHeartsPlayedCard {
  player_id: string;
  player_name: string;
  card: CancelHeartsCard;
  cancelled: boolean;
  winner: boolean;
}

export interface CancelHeartsHandRecord {
  hand_number: number;
  hand_points: Record<string, number>;
  total_score: Record<string, number>;
  moon_player?: string;
}

export interface CancelHeartsPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  cards_left: number;
  hand_points: number;
  total_score: number;
  tricks_won: number;
  has_passed: boolean;
  is_turn: boolean;
  is_leader: boolean;
}

export interface CancelHeartsSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  hand?: CancelHeartsCard[];
  passed_in_ids?: number[];
  pending_pass_ids?: number[];
  legal_card_ids?: number[];
  can_pass: boolean;
  can_play_card: boolean;
}

export interface CancelHeartsGameView {
  room_code: string;
  phase: CancelHeartsPhase;
  paused: boolean;
  hand_number: number;
  trick_number: number;
  total_tricks: number;
  intro_stage: number;
  intro_total_stages: number;
  options: CancelHeartsOptions;
  pass_dir?: CancelHeartsPassDir;
  hearts_broken: boolean;
  kitty_count: number;
  pot_cards_count: number;
  pot_points: number;
  led_suit?: CancelHeartsSuit;
  leader_id?: string;
  active_player_id?: string;
  active_player_name?: string;
  current_trick?: CancelHeartsPlayedCard[];
  last_trick_winner_id?: string;
  last_trick_winner_name?: string;
  last_trick_cancelled: boolean;
  last_trick_points: number;
  last_trick_took_kitty: boolean;
  last_trick_kitty_pts: number;
  last_moon_shooter?: string;
  players: CancelHeartsPlayerView[];
  winner_ids?: string[];
  history?: CancelHeartsHandRecord[];
  self?: CancelHeartsSelfView;
}

// ============================================================================
// LAST CLUE STANDING (JUST ONE ADAPTATION) TYPES
// ============================================================================

export type LastCluePhase =
  | 'lobby'
  | 'intro'
  | 'write_clues'
  | 'review_clues'
  | 'guess'
  | 'round_result'
  | 'game_over';

export type LastClueStatus = 'valid' | 'duplicate' | 'invalid_target' | 'manual_zap';
export type LastClueOutcome = 'correct' | 'passed' | 'wrong';

export interface LastCluePackInfo {
  id: string;
  label: string;
  count: number;
}

export interface LastCluePacksInfo {
  packs: LastCluePackInfo[];
  total_words: number;
}

export interface LastClueOptions {
  deck_size: number; // 13, 7, or 5
  packs: string[];
  skip_intro: boolean;
}

export interface LastCluePlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  is_guesser: boolean;
  has_submitted: boolean;
}

export interface LastClueSlotView {
  index: number;
  player_id: string;
  player_name: string;
  slot: number;
  word?: string;
  status: LastClueStatus;
  zapped: boolean;
  hidden: boolean;
}

export interface LastClueRecord {
  card_number: number;
  mystery_word: string;
  pack_label: string;
  guesser_id: string;
  guesser_name: string;
  outcome: LastClueOutcome;
  guess_text?: string;
  surviving_count: number;
  zapped_count: number;
  burned_extra: boolean;
  clues: {
    index: number;
    player_id: string;
    player_name: string;
    slot: number;
    word: string;
    status: LastClueStatus;
  }[];
}

export interface LastClueSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  is_guesser: boolean;
  mystery_word?: string;
  my_clues?: string[];
  can_submit_clues: boolean;
  can_review_clues: boolean;
  can_guess: boolean;
}

export interface LastClueGameView {
  room_code: string;
  phase: LastCluePhase;
  paused: boolean;
  card_number: number;
  deck_size: number;
  deck_remaining: number;
  score: number;
  passed_count: number;
  wrong_count: number;
  burned_count: number;
  streak: number;
  best_streak: number;
  clues_per_giver: number;
  intro_stage: number;
  intro_total_stages: number;
  options: LastClueOptions;
  pack_label?: string;
  guesser_id?: string;
  guesser_name?: string;
  mystery_word?: string;
  submitted_givers: number;
  total_givers: number;
  surviving_count: number;
  zapped_count: number;
  clues?: LastClueSlotView[];
  last_outcome?: LastClueOutcome;
  last_guess?: string;
  last_burned_extra: boolean;
  rating_title?: string;
  rating_subtitle?: string;
  coop_won: boolean;
  players: LastCluePlayerView[];
  history?: LastClueRecord[];
  self?: LastClueSelfView;
}

// ============================================================================
// MIDNIGHT SWAP (ONE NIGHT ULTIMATE WEREWOLF ADAPTATION) TYPES
// ============================================================================

export type MSRole =
  | 'shadow'
  | 'acolyte'
  | 'twin'
  | 'oracle'
  | 'pickpocket'
  | 'trickster'
  | 'sleepwalker'
  | 'nightowl'
  | 'vigilante'
  | 'jester'
  | 'townsfolk';

export type MSTeam = 'town' | 'shadow' | 'solo';
export type MSPreset = 'classic' | 'full_moon' | 'twilight';
export type MSPhase =
  | 'lobby'
  | 'intro'
  | 'deal_peek'
  | 'night'
  | 'day_debate'
  | 'vote'
  | 'reveal';

export interface MSRoleMeta {
  id: MSRole;
  name: string;
  team: MSTeam;
  icon: string;
  wake_order: number;
  summary: string;
}

export interface MSOptions {
  preset: MSPreset;
  debate_timer_sec: number;
  skip_intro: boolean;
}

export interface MSNightReplayEntry {
  step: number;
  role: MSRole;
  role_name: string;
  icon: string;
  actor_name: string;
  summary: string;
}

export interface MSPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  ready_night: boolean;
  ready_vote: boolean;
  has_voted: boolean;
  eliminated: boolean;
  votes_against?: number;
  starting_role?: MSRole;
  current_role?: MSRole;
  swapped?: boolean;
  vote_target_id?: string;
  won?: boolean;
}

export interface MSSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  starting_role?: MSRole;
  starting_meta: MSRoleMeta;
  night_log?: string[];
  is_active_night: boolean;
  is_lone_shadow: boolean;
  can_ready_night: boolean;
  can_act_night: boolean;
  can_ready_vote: boolean;
  can_vote: boolean;
  my_vote_target_id?: string;
}

export interface MidnightSwapGameView {
  room_code: string;
  phase: MSPhase;
  paused: boolean;
  intro_stage: number;
  intro_total_stages: number;
  options: MSOptions;
  role_pool?: MSRoleMeta[];
  night_step_idx: number;
  night_total_steps: number;
  active_night_role?: MSRole;
  active_night_meta?: MSRoleMeta;
  debate_ends_at?: string;
  debate_remaining_ms?: number;
  center_cards?: MSRoleMeta[];
  night_replay?: MSNightReplayEntry[];
  eliminated_ids?: string[];
  winning_teams?: MSTeam[];
  winner_ids?: string[];
  outcome_title?: string;
  outcome_detail?: string;
  players: MSPlayerView[];
  self?: MSSelfView;
}

// ============================================================================
// CIPHER GRID (CODENAMES ADAPTATION) TYPES
// ============================================================================

export type CipherMode = 'teams' | 'coop';
export type CipherTeam = 'crimson' | 'cobalt';
export type CipherRole = 'handler' | 'agent';
export type CipherTileColor = 'hidden' | 'crimson' | 'cobalt' | 'bystander' | 'blackout';
export type CipherPhase = 'lobby' | 'intro' | 'clue_turn' | 'guess_turn' | 'game_over';

export interface CipherOptions {
  mode: CipherMode;
  packs: string[];
  skip_intro: boolean;
}

export interface CipherPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  team: CipherTeam;
  role: CipherRole;
  connected: boolean;
}

export interface CipherTileView {
  index: number;
  word: string;
  revealed: boolean;
  color: CipherTileColor;
  revealed_by?: string;
  marked_by?: string[];
}

export interface CipherRevealLog {
  index: number;
  word: string;
  color: CipherTileColor;
  by_player: string;
  by_name: string;
}

export interface CipherClueRecord {
  turn_number: number;
  team: CipherTeam;
  handler_id: string;
  handler_name: string;
  word: string;
  count: number; // 1..9, 0, or -1 (Unlimited)
  reveals?: CipherRevealLog[];
}

export interface CipherSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  team: CipherTeam;
  role: CipherRole;
  key_colors?: CipherTileColor[]; // ONLY populated for Handlers!
  can_submit_clue: boolean;
  can_mark_tile: boolean;
  can_reveal_tile: boolean;
  can_pass_turn: boolean;
  my_marked_tile?: number;
}

export interface CipherGridGameView {
  room_code: string;
  phase: CipherPhase;
  paused: boolean;
  turn_number: number;
  intro_stage: number;
  intro_total_stages: number;
  options: CipherOptions;
  effective_mode: CipherMode;
  players: CipherPlayerView[];
  starting_team?: CipherTeam;
  active_team?: CipherTeam;
  active_handler_id?: string;
  active_handler_name?: string;
  tiles?: CipherTileView[];
  crimson_remaining: number;
  cobalt_remaining: number;
  crimson_total: number;
  cobalt_total: number;
  current_clue_word?: string;
  current_clue_count: number;
  guesses_made: number;
  guesses_allowed: number;
  last_reveal?: CipherRevealLog;
  winner_team?: CipherTeam;
  win_reason?: string;
  coop_won?: boolean;
  coop_rating?: string;
  history?: CipherClueRecord[];
  self?: CipherSelfView;
}

// ============================================================================
// SPECTRUM DIAL (WAVELENGTH ADAPTATION) TYPES
// ============================================================================

export type SpectrumMode = 'teams' | 'coop';
export type SpectrumTeam = 'solar' | 'pulse';
export type SpectrumBetSide = '' | 'left' | 'right';
export type SpectrumPhase =
  | 'lobby'
  | 'intro'
  | 'psychic_clue'
  | 'dial_turn'
  | 'rival_bet'
  | 'round_reveal'
  | 'game_over';

export interface SpectrumCard {
  id: string;
  pack: string;
  pack_label: string;
  left: string;
  right: string;
}

export interface SpectrumOptions {
  mode: SpectrumMode;
  target_score: number;
  packs: string[];
  skip_intro: boolean;
  typed_clues: boolean;
  catch_up_rule: boolean;
}

export interface SpectrumPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  team: SpectrumTeam;
  connected: boolean;
  is_psychic: boolean;
}

export interface SpectrumRoundRecord {
  round_number: number;
  active_team: SpectrumTeam;
  psychic_id: string;
  psychic_name: string;
  card: SpectrumCard;
  clue_text?: string;
  target_pos: number;
  dial_pos: number;
  points_scored: number;
  rival_bet?: SpectrumBetSide;
  rival_scored: number;
  catch_up_bonus: boolean;
  coop_bonus_card: boolean;
}

export interface SpectrumSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  team: SpectrumTeam;
  is_psychic: boolean;
  target_pos?: number;
  can_submit_clue: boolean;
  can_tune_dial: boolean;
  can_lock_dial: boolean;
  can_bet_side: boolean;
  my_dial_pos?: number;
  my_bet_side?: SpectrumBetSide;
}

export interface SpectrumGameView {
  room_code: string;
  phase: SpectrumPhase;
  paused: boolean;
  round_number: number;
  overtime: boolean;
  intro_stage: number;
  intro_total_stages: number;
  options: SpectrumOptions;
  effective_mode: SpectrumMode;
  players: SpectrumPlayerView[];
  active_team: SpectrumTeam;
  psychic_id?: string;
  psychic_name?: string;
  card?: SpectrumCard;
  clue_text?: string;
  dial_pos: number;
  live_dial_picks?: Record<string, number>;
  rival_bet?: SpectrumBetSide;
  rival_bet_votes?: Record<string, SpectrumBetSide>;
  target_pos?: number;
  last_points_scored: number;
  last_rival_scored: number;
  catch_up_triggered: boolean;
  coop_bonus_card: boolean;
  solar_score: number;
  pulse_score: number;
  coop_score: number;
  coop_cards_left: number;
  coop_rating?: string;
  winner_team?: SpectrumTeam;
  coop_won?: boolean;
  history?: SpectrumRoundRecord[];
  self?: SpectrumSelfView;
}

export interface CreateRoomResponse {
  room_code: string;
  host_token: string;
  join_url: string;
  tv_url: string;
}

// ============================================================================
// HIGH STAKES (WITS & WAGERS ADAPTATION) TYPES
// ============================================================================

export type HighStakesPhase =
  | 'lobby'
  | 'intro'
  | 'guess'
  | 'wager'
  | 'round_result'
  | 'game_over';

export interface HSPackMeta {
  id: string;
  name: string;
  description: string;
  count: number;
}

export interface HSOptions {
  total_rounds: number;
  guess_timer_sec: number;
  wager_timer_sec: number;
  packs: string[];
  skip_intro: boolean;
}

export interface HSBet {
  placed: boolean;
  slot_index: number;
  extra_chips: number;
}

export interface HSMatBetChip {
  player_id: string;
  player_name: string;
  avatar: string;
  bet_index: number;
  extra_chips: number;
  total_stake: number;
  locked: boolean;
}

export interface HSMatSlot {
  index: number;
  is_all_high: boolean;
  guess_value?: number;
  odds: number;
  player_ids?: string[];
  player_names?: string[];
  bets: HSMatBetChip[];
  is_winner: boolean;
}

export interface HSPlayerView {
  id: string;
  name: string;
  avatar: string;
  seat: number;
  connected: boolean;
  bankroll: number;
  closest_guesses: number;
  has_guessed: boolean;
  bets_placed: number;
  bets_locked: boolean;
  last_round_net: number;
  last_bonus: number;
  last_won_bet_cnt: number;
  rank?: number;
  won?: boolean;
}

export interface HSSelfView {
  player_id: string;
  name: string;
  avatar: string;
  seat: number;
  bankroll: number;
  available_to_risk: number;
  has_guessed: boolean;
  my_guess?: number;
  my_bets: [HSBet, HSBet];
  bets_locked: boolean;
  can_guess: boolean;
  can_wager: boolean;
  can_lock_bets: boolean;
}

export interface HSQuestionView {
  id: string;
  pack: string;
  prompt: string;
  unit: string;
  answer?: number;
  factoid?: string;
}

export interface HighStakesGameView {
  room_code: string;
  phase: HighStakesPhase;
  paused: boolean;
  intro_stage: number;
  intro_total_stages: number;
  options: HSOptions;
  available_packs: HSPackMeta[];
  round_number: number;
  total_rounds: number;
  is_final_round: boolean;
  question?: HSQuestionView;
  mat?: HSMatSlot[];
  winning_slot_index?: number;
  closest_bonus_ids?: string[];
  outcome_headline?: string;
  timer_ends_at?: string;
  timer_remaining_ms: number;
  players: HSPlayerView[];
  winner_ids?: string[];
  self?: HSSelfView;
}

export interface AvatarSpec {
  id: string;
  codename: string;
  src: string;
  accent: string;
}

export const AVATARS: AvatarSpec[] = [
  { id: 'op-1', codename: 'Viper', src: '/art/op-1.svg', accent: '#f59e0b' },
  { id: 'op-2', codename: 'Rook', src: '/art/op-2.svg', accent: '#10b981' },
  { id: 'op-3', codename: 'Cipher', src: '/art/op-3.svg', accent: '#fbbf24' },
  { id: 'op-4', codename: 'Duchess', src: '/art/op-4.svg', accent: '#60a5fa' },
  { id: 'op-5', codename: 'Bishop', src: '/art/op-5.svg', accent: '#fb923c' },
  { id: 'op-6', codename: 'Kestrel', src: '/art/op-6.svg', accent: '#34d399' },
  { id: 'op-7', codename: 'Orchid', src: '/art/op-7.svg', accent: '#fb7185' },
  { id: 'op-8', codename: 'Sable', src: '/art/op-8.svg', accent: '#94a3b8' },
];

export const GRID_COORDS = [
  'A1', 'B1', 'C1', 'D1',
  'A2', 'B2', 'C2', 'D2',
  'A3', 'B3', 'C3', 'D3',
  'A4', 'B4', 'C4', 'D4',
] as const;

export function avatarSrc(id: string): string {
  if (id.startsWith('eng-')) {
    const num = parseInt(id.replace(/\D+/g, ''), 10);
    const clamped = Number.isFinite(num) && num >= 1 ? ((num - 1) % 5) + 1 : 1;
    return `/art/secretai/eng-${clamped}.jpg`;
  }
  return AVATARS.find((a) => a.id === id)?.src ?? '/art/op-1.svg';
}

export function secretAIAvatarSrc(id: string): string {
  const num = parseInt(id.replace(/\D+/g, ''), 10);
  const clamped = Number.isFinite(num) && num >= 1 ? ((num - 1) % 5) + 1 : 1;
  return `/art/secretai/eng-${clamped}.jpg`;
}

export function avatarAccent(id: string): string {
  return AVATARS.find((a) => a.id === id)?.accent ?? '#f59e0b';
}

export function saPowerLabel(p: SAPower): string {
  switch (p) {
    case 'turing_test':
      return 'Turing Test';
    case 'priority_override':
      return 'Priority Override';
    case 'code_review':
      return 'Code Review';
    case 'unplug':
      return 'Unplug';
    default:
      return '';
  }
}

export function saPowerDescription(p: SAPower): string {
  switch (p) {
    case 'turing_test':
      return 'Secretly inspect 1 untested player’s affiliation (Human vs. Synthetic).';
    case 'priority_override':
      return 'Select any active player as the next System Admin; normal order resumes after.';
    case 'code_review':
      return 'Privately view the top 3 tiles of the Protocol Queue without reordering.';
    case 'unplug':
      return 'Permanently disconnect 1 player. Unplugging The Secret AI wins immediately for Humans.';
    default:
      return '';
  }
}
