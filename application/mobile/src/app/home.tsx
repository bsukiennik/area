import { Link, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { Modal, SafeAreaView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';

import { shared } from '../styles/common';

export default function Home() {
  const { registered } = useLocalSearchParams<{ registered?: string }>();
  const [popupVisible, setPopupVisible] = useState(registered === '1');

  return (
    <SafeAreaView style={[shared.screen, styles.container]}>
      <View style={shared.centered}>
        <Text style={shared.brand}>AREA</Text>
      </View>
      <Link href="/" style={shared.back}>
        <Text style={shared.backText}>Log out</Text>
      </Link>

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
  popupButton: {
    backgroundColor: '#000000',
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
});
