---
title: 概要
---

- ルール ${\forall}\mathrm{E}$ は $\forall x \, \varphi$ から $\varphi[t/x]$ を推論し、${\forall}\mathrm{I}$ は $\varphi$ (@def:fnd-forall-rules) から $\forall x \, \varphi$ を推論します。用語は置換可能である必要があります。
- ${\forall}\mathrm{I}$ の固有変数条件は、前提条件 (@def:fnd-eigenvariable) の開いた仮定において $x$ が自由ではないことを示しています。これは「$x$ を任意にする」の正式な形式であり、これがないとルールは誤った文 (@fig:fnd-faulty-forall) を導き出します。
- ルール ${\exists}\mathrm{I}$ は、インスタンス $\varphi[t/x]$ から $\exists x \, \varphi$ を推論します。ルール ${\exists}\mathrm{E}$ は、$\exists x \, \varphi$ から $\psi$ を導出し、$\varphi$ から $\psi$ を導出します。ただし、$x$ は、$\psi$ または別のオープン仮定 (@def:fnd-exists-rules) では自由ではありません。 「$x$をこうしましょう」という形です。
- 等価性のルールは、$t = t$ と、$t$ の $t = u$ から $u$ への置き換え (@def:fnd-equality-rules) です。対称性、推移性、合同性が続きます (@prop:fnd-equality-derived)。
- 一次導出では、これらのルールと第 3 章 (@def:fnd-derivable) のルールが使用されます。これらは、量化子の否定法則 (@prop:fnd-quantifier-negation)、交換 $\exists x \, \forall y \, \varphi \vdash \forall y \, \exists x \, \varphi$ (@prop:fnd-exchange)、酒飲みの公式 (@prop:fnd-drinker)、および公理 (@prop:fnd-group-identity) から群に関する事実を導き出します。
- 健全性: $\Gamma \vdash \varphi$ の場合は、$\Gamma \models \varphi$ (@thm:fnd-soundness)。 ${\forall}\mathrm{I}$ と ${\exists}\mathrm{E}$ のケースでは一致補題が使用されており、そこで固有変数条件が必要になります。カウンターモデルは、導出が存在しないことを証明します (@cor:fnd-countermodel)。
- 理論とは文章の集合であり、$\bot$ (@def:fnd-consistent-theory) を導出しない場合には一貫性があります。モデルを伴う理論は一貫しています (@cor:fnd-consistent-if-model)。演繹定理は文 (@thm:fnd-deduction) に当てはまります。
- チェッカーは、有効な条件のスタック (@alg:fnd-eigenvariable) を使用して、ルールと同じウォークで固有変数条件をテストします。そのコストは、パス上の量化子のステップ数に応じて増加します (@prop:fnd-check)。
