import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { Modal, SafeAreaView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';

import { clearSession, getSession } from '../lib/auth';
import { shared } from '../styles/common';
import { colors } from '../styles/colors';

export default function Home() {
  const router = useRouter();
  const { registered } = useLocalSearchParams<{ registered?: string }>();
  const [popupVisible, setPopupVisible] = useState(registered === '1');
  const [session] = useState(getSession);

  function handleLogout() {
    clearSession();
    router.replace('/');
  }

  return (
    <SafeAreaView style={[shared.screen, styles.container]}>
      <View style={shared.centered}>
        <Text style={shared.brand}>AREA</Text>
        {session ? <Text style={styles.email}>{session.user.email}</Text> : null}
      </View>
      <TouchableOpacity style={shared.back} activeOpacity={0.8} onPress={handleLogout}>
        <Text style={shared.backText}>Log out</Text>
      </TouchableOpacity>

      <Modal
        visible={popupVisible}
        transparent
        animationType="fade"
        onRequestClose={() => setPopupVisible(false)}
      >
        <View style={shared.overlay}>
          <View style={shared.popup}>
            <Text style={shared.popupTitle}>Account created</Text>
            <Text style={shared.popupMessage}>
              Your account has been created successfully.
            </Text>
            <TouchableOpacity
              style={styles.popupButton}
              activeOpacity={0.8}
              onPress={() => setPopupVisible(false)}
            >
              <Text style={shared.primaryButtonText}>OK</Text>
            </TouchableOpacity>
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    padding: 28,
    justifyContent: 'space-between',
  },
  email: {
    marginTop: 12,
    fontSize: 14,
    color: colors.muted,
  },
  popupButton: {
    backgroundColor: colors.black,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
});
