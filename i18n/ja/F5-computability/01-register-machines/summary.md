---
title: 概要
---

- アルゴリズムは、有限データに個別のステップで作用する命令の有限リストであり、各ステップは命令とデータ (@sec:rgm-algorithms) によって固定されます。ヒルベルトの決定問題では、一次論理で妥当性を決定するアルゴリズムが求められました。何も存在しないことを証明するには、すべてのアルゴリズムの正確な定義が必要です。
- レジスタマシンは自然数を保持するレジスタ$R_0, R_1, \dots$を持ち、プログラムは命令$\mathrm{inc}(r)$、$\mathrm{dec}(r, k)$、$\mathrm{halt}$(@def:rgm-machine、@def:rgm-program、@fig:rgm-instructions)の番号付きリストです。構成 $(\ell; r_0, r_1, \dots)$ は次の構成を修正し、実行のトレースにはその構成がリストされます (@def:rgm-configuration、@alg:rgm-run)。 $x + y$ (@prop:rgm-add、@fig:rgm-opening) を使用して、$3x + 3y + 2$ ステップの後に停止を追加します。構成を繰り返す実行は停止しません (@fig:rgm-never-halts)。
- 部分関数 $f \colon A \rightharpoonup B$ は $A$ のサブセットで定義されています。 $f(a) \downarrow$ と $f(a) \uparrow$ は定義されているかどうかを示し、$\simeq$ はクLeanの等式 (@def:rgm-partial-function) です。プログラムは、$R_0$ の $f(x)$ を使用した $f(x) \downarrow$ のとき、ちょうど $x$ で停止したときに $f$ を計算します。また、あるプログラムが計算するとき (@def:rgm-computable)、$f$ は計算可能です。 Mult は $x(7y + 3) + 1$ ステップ (@prop:rgm-mult、@fig:rgm-flowchart) を実行し、Div は商と剰余を計算し、$y = 0$ (@prop:rgm-div、@fig:rgm-division) になっても停止しません。
- マクロの goto、clear、copy、call は、新しいレジスタを使用したプレーンな命令に展開され、展開により実行が維持されます (@alg:rgm-expand、@prop:rgm-macro、@fig:rgm-macro)。したがって、計算可能な関数は合成の下で閉じられます。
- ペアリング $\pi(m, n) = T(m + n) + n$ とそのコンポーネントは計算可能です (@alg:rgm-pair、@thm:rgm-pairing-computable、@fig:rgm-pairing)。反復ペアリングは、計算可能な長さとエントリ (@thm:rgm-sequence-coding、@fig:rgm-prime-powers) を使用して有限シーケンスを全単射的にコード化し、全単射ベース $b$ は文字列 (@prop:rgm-strings) をコード化します。したがって、数値はプログラムに必要なデータのすべてです。
- セットは、そのインジケーター関数が計算可能 (@def:rgm-decidable) の場合に決定可能です。命題論理の偶数、素数、トートロジーは決定可能であり、決定可能な集合は補数、和集合、積集合 (@thm:rgm-decidable-closure) で閉じられます。
- すべての数字は、正確に 1 つのプログラム $P_e$ (@prop:rgm-numbering) の数字です。計算可能な関数と数え切れないほど多くの関数 $\mathbb{N} \to \{ 0, 1 \}$ があり、対角関数 $d$ は合計であり計算できません (@thm:rgm-uncomputable-exists、@fig:rgm-counting)。

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \rightharpoonup B$ |ある集合から別の集合への部分関数 | @sec:rgm-computable |
| $f(a) \downarrow$ |部分関数の値について定義されている | @sec:rgm-computable |
| $f(a) \uparrow$ |部分関数の値については未定義です | @sec:rgm-computable |
| $x \simeq y$ |クLeanの等価性、両側が未定義、または両方が定義されていて等しい | @sec:rgm-computable |
| $\varphi_e$ |番号 $e$ のプログラムによって計算された部分関数。 |
