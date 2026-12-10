void main() {
  int tugas = 85;
  int uts = 80;
  int uas = 90;

  int total = tugas + uts + uas;
  double rataRata = total / 3;

  print("Nilai Tugas: $tugas");
  print("Nilai UTS  : $uts");
  print("Nilai UAS  : $uas");
  print("Total      : $total");
  print("Rata-rata  : $rataRata");

  bool lulus = rataRata >= 70;
  print("Lulus: $lulus");
}
