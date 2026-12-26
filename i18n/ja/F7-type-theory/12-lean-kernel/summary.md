---
title: 概要
---

- Lean 4 のカーネルは Lean のコードの約 1% であり、各宣言はそれを渡す必要があります (@fig:lkern-opening)。
- カーネル式には 12 個のコンストラクターがあり、宣言にはメタ変数や自由変数を保持できない場合があります (@def:lkern-expression、@fig:lkern-expr)。環境は 8 種類の定数を保持し、定義にはその高さ (@def:lkern-environment) でヒントが含まれます。
- ウィークヘッド正規形は、β、ζ、ι、射影、δ ステップ、およびリテラル (@def:lkern-whnf) の算術をとります。定義的等価性のチェックには 11 のステップ (@def:lkern-defeq、@fig:lkern-defeq) があり、その中には構造と証明の無関連性に関する η (@prop:lkern-eta-structure、@prop:lkern-proof-irrelevance) があり、高さによって展開されます (@fig:lkern-lazy)。
- `Nat` および `String` のリテラルはコンストラクターの用語を表し、カーネルはそれらをバイナリ (@prop:lkern-nat-literals) で計算します。
- 商は計算規則のある 4 つの定数であり、`Quot.sound` は規則のない公理であり、集合のモデル (@def:lkern-quot、@fig:lkern-quot、@thm:lkern-quot-sound) で発音されます。関数の拡張性はそれに続きます (@thm:lkern-funext)。
- 選択、`propext`、関数拡張性は除外中間 (@thm:lkern-diaconescu、@fig:lkern-diaconescu) を与え、`Classical.em` はこの証明 (@prop:lkern-em-classical) です。
- `#print axioms` は、使用のチェーン (@def:lkern-axiom-dependency、@prop:lkern-print-axioms) によって到達した公理を出力します。これらは宣言 (@thm:lkern-axiom-closure、@fig:lkern-axioms) には十分です。 Go プログラムはエクスポート (@alg:lkern-export、@fig:lkern-export) を読み取り、同じリストを計算し (@alg:lkern-axioms)、フラグメント (@alg:lkern-check) をチェックします。
- まだ信頼されているのは、カーネルのコード、`native_decide` とその公理 (@prop:lkern-native-decide)、`sorryAx`、カーネル、コンパイラー、ハードウェア周辺のパス (@fig:lkern-trust)、および型理論 (@thm:lkern-carneiro) です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathrm{bvar}\,i$ | de Bruijn インデックス $i$ を持つバインドされた変数 | |
| $\mathrm{Sort}\,u$ | $u$ レベルのようなもの | |
| $\mathrm{proj}\,S\,i\,t$ | $t$ のフィールド番号 $i$、構造体 $S$ の項 | |
| $\mathrm{regular}\,h$ |高さの定義のヒント $h$ | |
| $t \equiv s$ | $t$ と $s$ は定義上同じです。 |
| $\mathrm{Quot}\,r$ |関係 $r$ | による型の商|
| $\mathrm{Quot.mk}\,r\,a$ | $\mathrm{Quot}\,r$ の $a$ のクラス | |
| $\mathrm{choose}\,h$ |選択によって $h : \exists x,\ P\,x$ に与えられる要素 | |
| $D(d)$ |宣言 $d$ の公理 | |
