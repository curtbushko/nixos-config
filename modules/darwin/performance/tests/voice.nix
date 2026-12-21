# Run with: nix-instantiate --eval --strict modules/darwin/performance/tests/voice.nix
let
  module = import ../default.nix {
    config = {};
    lib = {};
    pkgs = {};
  };
  prefs = module.system.defaults.CustomUserPreferences;
  activation = module.system.activationScripts.postActivation.text;
  contains = needle: builtins.replaceStrings [needle] [""] activation != activation;
in
  assert prefs."com.apple.Siri".VoiceTriggerEnabled == false;
  assert prefs."com.apple.Siri".TypeToSiriEnabled == false;
  assert prefs."com.apple.Siri".LockscreenEnabled == false;
  assert prefs."com.apple.Siri".SiriPrefsContinuityEnabled == false;
  assert prefs."com.apple.assistant.support"."Assistant Enabled" == 0;
  assert prefs."com.apple.assistant.support"."Dictation Enabled" == false;
  assert prefs."com.apple.HIToolbox".AppleDictationAutoEnable == false;
  assert prefs."com.apple.speech.recognition.AppleSpeechRecognition.prefs".DictationIMMasterDictationEnabled == false;
  assert prefs."com.apple.voicetrigger"."VoiceTrigger Enabled" == false;
  assert prefs."com.apple.voicetrigger"."Remote Darwin VoiceTrigger Enabled" == false;
  assert prefs."com.apple.MobileSMS".messageSummarizationEnabled == false;
  assert prefs."com.apple.mail".DisableAutomaticMessageSummarization == true;
  assert prefs."com.apple.mail".PersonalizedSmartReplies == false;
  assert prefs."com.apple.mail".ShowSmartReplySuggestions == false;
  assert prefs."com.apple.ncprefs".summarize_previews == false;
  assert builtins.all contains [
    "com.apple.corespeechd"
    "com.apple.assistant_cdmd"
    "com.apple.siriusergroundingd"
    "com.apple.DictationIM"
    ''launchctl disable "gui/$USER_UID/$voice_service"''
    ''launchctl bootout "gui/$USER_UID/$voice_service"''
    "Could not disable"
  ]; true
