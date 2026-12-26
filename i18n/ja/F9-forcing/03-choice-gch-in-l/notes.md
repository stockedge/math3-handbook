---
title: 注意事項
---

## 歴史

Kurt Gödel は 1938 年 [@godel1938] に AC と GCH の一貫性を発表し、1940 年の彼の本には完全な証明 [@godel1940] が記載されています。ロナルド ジェンセンは、$\mathbf{L}$ をさらに詳しく研究しました。文書 [@jensen1972] には、$\mathbf{L}$ のダイヤモンド原理とサスリン ツリーが含まれています。

Michael Suslin の質問は、Fundamenta Mathematicae [@suslin1920] の第 1 巻の問題 3 です。 Đuro Kurepa は、分岐セット [@kurepa1935] に関する作品の中で、それを木に関する質問に変えました。この作品にはナハマン・アロンザインの木も含まれています。スタンリー・テネンバウム [@tennenbaum1968] とトーマス・ジェック [@jech1967] は、ZFC がサスリンラインの存在を否定していないことを強引に示しました。 Robert Solovay と Tennenbaum は、ZFC が [@solovaytennenbaum1971] を証明していないことを示しました。

## どこへ行くのか

第 6 章と第 8 章は GCH のモデルから始まることが多く、@thm:gchl-consistency はそれを無料で提供します。セクション 7.6 ではポーズセットとして Suslin ツリーを使用し、セクション 9.4 と 9.7 ではそれらを使用しないモデルを示します。第 10 章では、測定可能な基数に対して凝縮補題を使用します。セクション 11.6 では、$\mathbf{L}$ の実数とその順序について説明します。

## その他の書籍

書籍 [@kunen2011, Sections II.6, III.5 and III.7] および [@jech2003, Chapters 9, 13 and 15] では、この章のすべての主題が扱われます。 [@devlin1984] という本は、最初のページから最後まで $\mathbf{L}$ について書かれています。

Mathlib には、クラブが `IsClub`、固定セットが `IsStationary`、枢機卿 $\mathfrak{c}$ と $\aleph_1$ が `Cardinal.continuum` と `Cardinal.aleph 1` [@mathlib2026] として存在します。 GCH は 1 行で記述できます。クラス $\mathbf{L}$ と Suslin ツリーはまだ存在しません。
