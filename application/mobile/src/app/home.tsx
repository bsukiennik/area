import { Link, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { Modal, SafeAreaView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';

export default function Home() {
  const { registered } = useLocalSearchParams<{ registered?: string }>();
  const [popupVisible, setPopupVisible] = useState(registered === '1');

  return (
    <SafeAreaView style={styles.container}>
      <View style={styles.content}>
        <Text style={styles.brand}>AREA</Text>
        <Text style={styles.subtitle}>You are logged in.</Text>
      </View>
      <Link href="/" style={styles.back}>
        <Text style={styles.backText}>Log out</Text>
      </Link>

      <Modal
        visible={popupVisible}
        transparent
        animationType="fade"
        onRequestClose={() => setPopupVisible(false)}
      >
        <View style={styles.overlay}>
          <View style={styles.popup}>
            <Text style={styles.popupTitle}>Account created</Text>
            <Text style={styles.popupMessage}>
              Your account has been created successfully.
            </Text>
            <TouchableOpacity
              style={styles.popupButton}
              activeOpacity={0.8}
              onPress={() => setPopupVisible(false)}
            >
              <Text style={styles.popupButtonText}>OK</Text>
            </TouchableOpacity>
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#ffffff',
    padding: 28,
    justifyContent: 'space-between',
  },
  content: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  brand: {
    fontSize: 56,
    fontWeight: '700',
    letterSpacing: 8,
    color: '#000000',
  },
  subtitle: {
    marginTop: 16,
    fontSize: 16,
    color: '#6b6b6b',
  },
  back: {
    alignSelf: 'center',
    paddingVertical: 16,
  },
  backText: {
    fontSize: 16,
    color: '#6b6b6b',
  },
  overlay: {
    flex: 1,
    backgroundColor: 'rgba(0, 0, 0, 0.45)',
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 28,
  },
  popup: {
    width: '100%',
    backgroundColor: '#ffffff',
    borderRadius: 16,
    padding: 24,
    gap: 12,
  },
  popupTitle: {
    fontSize: 22,
    fontWeight: '700',
    color: '#000000',
  },
  popupMessage: {
    fontSize: 15,
    color: '#6b6b6b',
    lineHeight: 22,
  },
  popupButton: {
    backgroundColor: '#000000',
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
  popupButtonText: {
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '600',
    letterSpacing: 0.5,
  },
});
