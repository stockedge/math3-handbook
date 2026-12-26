---
title: 概要
---

- リテラルは変数またはその否定であり、節はリテラルの論理和 (@def:bool-literal) です。 CNF は文節の結合 (@def:bool-cnf) であり、DNF はリテラルの結合の論理和 (@def:bool-dnf) です。
- 各式は DNF および CNF (@thm:bool-normal-form) に相当します。表から読み取るか、論理の法則 (@alg:bool-cnf) で書き直します。一部の式では、指数関数的なサイズ (@prop:bool-cnf-blowup) の CNF が必要です。
- 各ブール関数は、$\neg$、$\wedge$、$\vee$ (@thm:bool-functional-completeness) の式の関数であるため、$\{\neg, \wedge\}$、$\{\to, \bot\}$、および $\{\uparrow\}$ は機能的に完全です。 $\{\wedge, \vee, \to\}$ はそうではありません。すべての変数が true (@prop:bool-monotone-incomplete) の場合、式は true になります。
- ブール代数は、@def:bool-algebra の公理を使用して、0 と 1 を結合、結合、補完します。例: $\mathcal{P}(X)$、$\mathbf{2}$、$\mathbb{N}$ の有限および有限サブセット、およびモジュロ等価公式のリンデンバウム代数 $\mathcal{L}_V$ (@prop:bool-lindenbaum)。公理から @prop:bool-laws の法則が成り立ち、$a \wedge b = a$ の場合は $a \leq b$ の法則に従います。 $\mathcal{L}_V$ では、この順序は $\models$ です。ブール代数は $aa = a$ (@prop:bool-ring) のリングです。
- アトムは最小の非ゼロ要素 (@def:bool-atom) です。有限ブール代数はその原子の累乗集合 (@thm:bool-finite-representation) と同型であるため、$2^n$ の要素を持ちます。 $n$ 変数を含む $\mathcal{L}_V$ の場合、これにより $2^{2^n}$ クラスと DNF が再度提供されます。
- フィルターはミート下と上向きに1つずつ閉じたセット(@def:bool-filter)、ウルトラフィルターは最大限の適切なフィルター(@def:bool-ultrafilter)です。適切なフィルターとは、$a$ (@prop:bool-ultrafilter-char) ごとに $a$ または $a'$ が含まれている場合に限外フィルターです。ウルトラフィルターは、準同型を $\mathbf{2}$ に照合し、$\mathcal{L}_V$ については真理値の割り当てを照合します。
- 可算ブール代数では、各適切なフィルターはウルトラフィルター (@lem:bool-ultrafilter-exists) 内にあり、Zorn の補題によって条件が除去されます。ストーンの定理: 各ブール代数は、$a \mapsto \{U : a \in U\}$ (@thm:bool-stone) により、集合の代数と同型です。
- SAT は、有限の節セットが満たされるかどうかを尋ねます (@def:bool-sat)。ホーン式の場合、マーキング アルゴリズムは線形時間 (@thm:bool-horn-sat) で決定します。 Tseitin 変換は、各式を、式が (@prop:bool-tseitin) である場合に正確に満足できる線形サイズの CNF に変換します。クックの定理によれば、NP の各問題は SAT に帰着します。
- DPLL はユニット伝播、純粋なリテラル、および分割を使用します (@alg:bool-dpll) が、これは正しい (@prop:bool-dpll-correct) です。鳩の穴式 $P_n$ では、指数関数的な時間が必要です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $p \uparrow q$ |両方の部分が値 1 を持つ場合にのみ値 0 を持つ接続 NAND | @sec:bool-complete-sets |
| $a'$ |ブール代数の要素の補数 | @sec:bool-algebras |
| $a \oplus b$ |ブール環の合計、$(a \wedge b') \vee (a' \wedge b)$ | |
| $\mathbf{2}$ | 2 つの要素 0 と 1 を持つブール代数 | @sec:bool-algebras |
| $\mathcal{L}_{V}$ |一連の変数内の式のリンデンバウム代数、モジュロ論理等価 | @sec:bool-algebras |
| $\operatorname{At}(B)$ |ブール代数の原子の集合 | @sec:bool-atoms |
| $\operatorname{Ult}(B)$ |ブール代数のウルトラフィルターのセット | @sec:bool-ultrafilters |
