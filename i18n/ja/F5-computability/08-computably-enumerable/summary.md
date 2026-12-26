---
title: 概要
---

- 部分計算可能関数のドメイン $W_e$ である場合、セットは計算可能に列挙可能です。同等に、それは 1 の範囲、空、合計 1 の範囲、または決定可能な関係 (@def:cenum-ce、@thm:cenum-equivalent-forms、@fig:cenum-forms) の射影です。 C.E.セットは、和集合、交差、プリイメージ、射影 (@prop:cenum-union、@prop:cenum-projection) の下で閉じられます。
- 集合は、その集合とその補数が c.e. であるときに正確に決定可能です。ディサイダーは 2 つのリスター (@thm:cenum-complement、@alg:cenum-decide、@fig:cenum-two-listers) のいずれかを待機します。 $K$ および $K_0$ は c.e.です。決定不可能であるため、それらの補数は c.e. ではありません。 (@prop:cenum-k-ce)。
- c.e.を使用した理論の結果公理は c.e. を形成します。設定されており、そのような完全な理論は決定可能です (@thm:cenum-theories、@prop:cenum-complete-decidable、@fig:cenum-theory)。
- Rice-Shapiro: 関数は c.e. にあります。クラスの有限部分が存在する場合に正確にクラスを作成します。したがって、$\mathrm{Tot}$、$\overline{\mathrm{Tot}}$、$E$、および $\mathrm{Fin}$ は C.E ではありません。 (@thm:cenum-rice-shapiro、@prop:cenum-tot、@fig:cenum-rice-shapiro、@fig:cenum-landscape)。
- クLeanの再帰定理: 計算可能なすべての合計 $f$ には、$\varphi_{f(e)} = \varphi_e$ を含む $e$ があり、実際には無限に多くなります。パラメータ付きのバージョンも有効です。ライスの定理を再度証明します (@thm:cenum-recursion、@prop:cenum-parameters、@fig:cenum-recursion)。
- 独自の番号を出力するプログラムもあれば、穴のあるテンプレートによって独自のテキストを出力するプログラムもあります。 F2 の対角補題も同じ構造 (@prop:cenum-quine、@fig:cenum-quine) です。
- $\{ e : \varphi_e(e) = 0 \}$ と $\{ e : \varphi_e(e) = 1 \}$ は互いに素であり、帰納的に分離できません (@def:cenum-inseparable、@thm:cenum-inseparable、@fig:cenum-inseparable)。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\overline{A}$ |補数 $\mathbb{N} \setminus A$ | |
| $\theta \subseteq \psi$ | $\psi$ は有限関数 $\theta$ | を拡張します。 |
| $E$ |空の関数のインデックス | @sec:cenum-rice-shapiro |
| $\mathrm{Fin}$ |有限領域を持つインデックス | @sec:cenum-rice-shapiro |
