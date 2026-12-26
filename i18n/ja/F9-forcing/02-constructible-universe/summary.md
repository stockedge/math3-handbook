---
title: 概要
---

- $\operatorname{Def}(A)$ は、パラメータ (@def:cstr-def) を使用して $(A, \in)$ に対して数式で定義される $A$ のサブセットのセットです。有限の $A$ の場合、これらはすべてサブセットです。 $A$ も推移的な場合、パラメーターは必要ありません (@prop:cstr-def-finite)。
- 定義可能なべき乗集合は、べき乗集合公理 (@prop:cstr-def-absolute) を持たない ZF の推移モデルでは絶対的です。
- ステージ $L_\alpha$ は $\emptyset$ から始まり、サクセサで $\operatorname{Def}$、リミットで結合 (@def:cstr-l) となります。それらは推移的であり、選択公理 (@prop:cstr-levels) なしで、$L_\alpha \cap \mathbf{Ord} = \alpha$ および無限 $\alpha$ の $|L_\alpha| = |\alpha|$ を満たします。
- $L_{\omega + 1}$ 内の $\omega$ のサブセットは算術サブセットです。算術の真の文のセットは、$L_{\omega + 2}$ (@prop:cstr-arithmetical) に表示されます。
- ZF の各公理は、$\mathbf{L}$ (@thm:cstr-zf) で真になります。分離には式（@lem:cstr-reflection）を反映したステージを使用します。
- $\mathbf{L}$ は $\mathbf{V} = \mathbf{L}$ を満たし、各内部モデル (@thm:cstr-minimal) に含まれます。したがって、$\mathbf{V} = \mathbf{L}$ と選択公理は ZF (@cor:cstr-v-equals-l) に対して一貫しています。
- 文 $\sigma$ が true である推移集合は、極限順序数 $\delta > \omega$ (@thm:cstr-recognition) を持つステージ $L_\delta$ です。この文は、通常の不可算 $\kappa$ (@prop:cstr-l-kappa) ごとに $L_\kappa$ で true になります。
- $\mathbf{L}[A]$ は $A$ を質問として使用し、ZFC を満たします。 $\mathbf{L}(A)$ は要素として $A$ を持ち、ZF (@thm:cstr-l-of-a) を満たします。
- $\mathbf{HOD}$ は、順序数で名前を付けることができるセットと、その下のすべてのセット (@def:cstr-od) で構成されます。 ZF は、選択公理 (@thm:cstr-hod) を使用して内部モデルであることを証明します。
- 有限セットの定義可能なサブセットは、何度も切り取られるタプルのセルから得られます (@alg:cstr-def)。推移的なセットの場合は、ペアで十分です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{Def}(A)$ | $A$ の定義可能なサブセット | |
| $L_\alpha$ |構築可能な階層のステージ $\alpha$ | |
| $\mathbf{L}$ |構築可能なセットのクラス | @sec:cstr-levels |
| $\mathrm{Tr}$ |算術の真の文のゲーデル数 | @sec:cstr-levels |
| $\mathbf{V} = \mathbf{L}$ |構成可能性の公理 | @sec:cstr-minimal |
| $\sigma$ |段階を認識する文 | @sec:cstr-recognition |
| $\mathbf{L}[A]$ |最小の内部モデル $N$ と $A \cap N \in N$。 $A$ は述語です | |
| $\mathbf{L}(A)$ |最小のインナーモデル $N$ と $A \in N$ | |
| $\mathrm{OD}$ |順序定義可能な集合のクラス | @sec:cstr-hod |
| $\mathbf{HOD}$ |遺伝的に順序付けされた定義可能な集合のクラス | @sec:cstr-hod |
