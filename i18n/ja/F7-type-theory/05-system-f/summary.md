---
title: 概要
---

- システム F は、単純に型指定された λ 計算 (@def:sysf-types、@def:sysf-typing) に型変数、型 $\forall X.A$、項 $\Lambda X.M$ および $M\,[A]$ を追加します。 1 つの用語がすべてのタイプ (@fig:sysf-opening) に対応し、チェッカーは用語の形式ごとに 1 つのルールに従います (@alg:sysf-check)。
- 置換、主語削減、およびチャーチとロッサーの定理は、第 2 章と同様に成立します (@prop:sysf-substitution、@thm:sysf-subject-reduction、@thm:sysf-church-rosser)。 Curry のスタイルでは、型指定可能性と型チェックは決定不可能です (@thm:sysf-wells)。
- System F は、ブール値、数値、積、合計、リスト、および空の型を、その動作によってエンコードします (@def:sysf-encoding)。エンコーディングの閉じた正規項は期待されるもの (@prop:sysf-booleans)、算術演算 (@prop:sysf-numerals) であり、先行関数は $n$ (@prop:sysf-predecessor、@fig:sysf-pred) で時間的に線形に定義可能です。
- 論理として読み取ると、システム F は 2 次命題論理であり、$\wedge$、$\vee$、$\bot$、$\exists$ をそのルール (@prop:sysf-connectives) で定義します。
- 量化子 $\forall X$ は、それ自体を含むすべての型に及びます。この予測不能性により、セット内のモデル (@thm:sysf-reynolds) は除外されます。 Lean では、`Prop` に対してのみ許可されます。
- 型の関係解釈により、抽象化定理が得られます。つまり、すべての項はそれ自体に関連しています (@def:sysf-relation、@lem:sysf-relation、@thm:sysf-abstraction、@fig:sysf-relation)。その自由定理は、$\forall X.X \to X$ の項が単位であり、$\forall X.\mathrm{List}\,X \to \mathrm{List}\,X$ の項が自然変換の 2 乗である $\mathrm{map}$ (@thm:sysf-identity、@prop:sysf-map、@fig:sysf-free-theorem) と可換であると述べています。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\forall X.A$ |すべてのタイプで機能する用語のタイプ|
| $\Lambda X.M$ |型変数に対する用語の抽象化 | @sec:sysf-rules |
| $M\,[A]$ |型への用語の適用 | @sec:sysf-rules |
| $\operatorname{FTV}(A)$ |型またはコンテキストの自由型変数 | @sec:sysf-rules |
| $\lvert M \rvert$ |型を削除した用語の消去 | @sec:sysf-rules |
| $\mathrm{Bool}$、$\mathrm{Nat}$、$\mathrm{List}\,A$ |エンコードされたブール値、数値、リスト | |
| $A \times B$、$A + B$ |エンコードされた積と和 | |
| $\bot$ |システム F | の空のタイプ $\forall X.X$ |
| $\exists Y.A$ |エンコードされた存在量化子 | @sec:sysf-logic |
| $R : B \leftrightarrow C$ | 2 つのタイプの閉じた項間の関係 | @sec:sysf-parametricity |
| $[\![A]\!]\rho$ |環境内の型のリレーショナル解釈 | @sec:sysf-parametricity |
| $\rho_1 A$、$\rho_2 A$ |環境内の型の 2 つのインスタンス | |
