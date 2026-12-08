import { Link, useRouter } from 'expo-router';
import { useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';

import { shared } from '../styles/common';

export default function Register() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  const rules = [
    { label: 'More than 8 characters', met: password.length > 8 },
    { label: 'At least 1 capital letter', met: /[A-Z]/.test(password) },
    { label: 'At least 1 number', met: /[0-9]/.test(password) },
    { label: 'At least 1 special character', met: /[^A-Za-z0-9]/.test(password) },
  ];
  const isValid = rules.every((rule) => rule.met);

  return (
    <SafeAreaView style={[shared.screen, styles.container]}>
      <KeyboardAvoidingView
        style={shared.centered}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <View style={shared.form}>
          <Text style={shared.title}>Create account</Text>

          <View style={shared.field}>
            <Text style={shared.label}>Email</Text>
            <TextInput
              style={shared.input}
              value={email}
              onChangeText={setEmail}
              placeholder="you@example.com"
              placeholderTextColor="#9b9b9b"
              keyboardType="email-address"
              autoCapitalize="none"
              autoCorrect={false}
              autoComplete="email"
            />
          </View>

          <View style={shared.field}>
            <Text style={shared.label}>Password</Text>
            <TextInput
              style={shared.input}
              value={password}
              onChangeText={setPassword}
              placeholder="••••••••"
              placeholderTextColor="#9b9b9b"
              secureTextEntry
              autoCapitalize="none"
              autoComplete="new-password"
            />
          </View>

          <View style={styles.rules}>
            {rules.map((rule) => (
              <View key={rule.label} style={styles.rule}>
                <View style={[styles.dot, rule.met && styles.dotMet]} />
                <Text style={[styles.ruleText, rule.met && styles.ruleTextMet]}>
                  {rule.label}
                </Text>
              </View>
            ))}
          </View>

          <Text style={[styles.infoText, isValid && styles.infoTextHidden]}>
            Your password does not meet all the requirements above.
          </Text>

          <TouchableOpacity
            style={[shared.primaryButton, styles.primaryButton, !isValid && styles.primaryButtonDisabled]}
            activeOpacity={0.8}
            disabled={!isValid}
            onPress={() =>
              router.replace({ pathname: '/home', params: { registered: '1' } })
            }
          >
            <Text style={shared.primaryButtonText}>Register</Text>
          </TouchableOpacity>
        </View>
      </KeyboardAvoidingView>

      <Link href="/" style={shared.back}>
        <Text style={shared.backText}>Back</Text>
      </Link>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    paddingHorizontal: 28,
    paddingBottom: 24,
  },
  primaryButton: {
    marginTop: 8,
  },
  primaryButtonDisabled: {
    opacity: 0.3,
  },
  rules: {
    gap: 10,
  },
  rule: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  dot: {
    width: 10,
    height: 10,
    borderRadius: 5,
    borderWidth: 1.5,
    borderColor: '#9b9b9b',
  },
  dotMet: {
    backgroundColor: '#000000',
    borderColor: '#000000',
  },
  ruleText: {
    fontSize: 14,
    color: '#9b9b9b',
  },
  ruleTextMet: {
    color: '#000000',
    fontWeight: '600',
  },
  infoText: {
    fontSize: 13,
    color: '#d00000',
    textAlign: 'center',
    marginBottom: -20,
  },
  infoTextHidden: {
    opacity: 0,
  },
});
